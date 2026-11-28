# StockFlow — Inventory & Sales Management

StockFlow is a full-stack inventory and sales vertical slice built with **Go**, **PostgreSQL**, and **React + TypeScript (Vite)**. It focuses on transactional data integrity, concurrency-safe stock deductions, clear API error contracts, and a restrained warehouse admin interface connected directly to the live Go API.

## Implemented Features

- **Product catalog management:** Create, edit (immutable SKU, stock managed exclusively via movements), delete (blocked with `409 PRODUCT_HAS_HISTORY` when movements or order items exist), debounced search (300 ms), server-side status filtering (`all`, `active`, `inactive`, `low_stock`), and server-side pagination.
- **Transactional stock adjustments:** Inbound (`in`) and outbound (`out`) adjustments with mandatory movement ledger writes in the same database transaction, row-level locking against overdraw, and `409 INSUFFICIENT_STOCK` reporting available stock.
- **Stock movement history:** Newest-first movement log per SKU with relative times in the catalog table and exact timestamps on hover and inside the detail modal.
- **Atomic sales orders:** Multi-item order creation with server-side validation, database-sourced unit pricing (client-supplied prices/totals ignored), integer overflow checks, atomic multi-SKU deduction, and complete rollback on any failure.
- **Idempotent order cancellation:** Order inspection (`GET /api/orders/{id}` and recent orders list) and single-execution cancellation (`POST /api/orders/{id}/cancel`) that restores stock and writes inbound movements exactly once.
- **Server-derived summary cards:** Total products, active products, total stock value (`SUM(price * stock)`), and low-stock count (`stock <= 10`) computed directly in PostgreSQL and refreshed after every mutation.

## Prerequisites

- **Go:** 1.22+ (verified on Go 1.25.5)
- **Node.js & npm:** Node 20+ (verified on Node v20.19.5 / npm 10.8.2)
- **Docker & Docker Compose:** Docker Compose v2 (verified on Docker 28.5.1 / Compose v2.40.3)

## Quick Start

### 1. Start PostgreSQL (with automatic schema migration & seed)

```bash
docker compose up -d --wait
```

PostgreSQL mounts `./backend/migrations` into `/docker-entrypoint-initdb.d`, so `001_create_tables.sql` and `002_seed_products.sql` execute automatically **when the `stockflow_pgdata` volume is initialized for the first time**.

To reset the local database and re-run migrations and seed data from scratch:

> **Warning:** `docker compose down -v` permanently deletes the local PostgreSQL data volume.

```bash
docker compose down -v
docker compose up -d --wait
```

### 2. Run the Go API

Copy `.env.example` if you want to customize environment variables, or use the local defaults directly:

```bash
cd backend
go run ./cmd/api
```

Verify readiness:

```bash
curl http://localhost:8080/api/health
```

### 3. Run the React Frontend (Vite)

In a second terminal:

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`. Vite proxies all `/api/*` requests to `http://localhost:8080` (configurable via `VITE_API_TARGET`), so no CORS relaxation is required in development.

## Environment Variables

See [`.env.example`](./.env.example):

| Variable | Default | Description |
|---|---|---|
| `DATABASE_URL` | `postgres://stockflow:stockflow@localhost:5432/stockflow?sslmode=disable` | PostgreSQL connection string used by the Go API |
| `API_ADDR` | `:8080` | HTTP listen address for the Go API |
| `TEST_DATABASE_URL` | `postgres://stockflow:stockflow@localhost:5432/stockflow_test?sslmode=disable` | Disposable PostgreSQL database used by `go test` |
| `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` / `POSTGRES_PORT` | `stockflow` / `stockflow` / `stockflow` / `5432` | Docker Compose PostgreSQL settings |

## API Contract

All endpoints live under `/api` and return JSON (except `204 No Content`).

### Core & Additive Endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/health` | Readiness probe checking PostgreSQL connectivity |
| `GET` | `/api/summary` | *(Additive)* Global PostgreSQL aggregates (`total_products`, `active_products`, `total_stock_value`, `low_stock_products`) |
| `GET` | `/api/products?search=&status=&page=&limit=` | Paginated catalog with `last_movement_at`. *(Additive `status`: `all` \| `active` \| `inactive` \| `low_stock` where `stock <= 10`)* |
| `POST` | `/api/products` | Create a product (`201 Created`). Initial stock is always `0`. |
| `PUT` | `/api/products/{id}` | Update `name`, `price`, and optional `is_active` (defaults to current status if omitted). Returns `404` when missing. SKU is immutable; stock cannot be set here. |
| `DELETE` | `/api/products/{id}` | Delete a product (`204 No Content`). Returns `409 PRODUCT_HAS_HISTORY` if movements or order items exist. |
| `POST` | `/api/products/{id}/stock` | Apply one `in` or `out` stock adjustment and write a movement atomically. |
| `GET` | `/api/products/{id}/movements` | Movement history newest-first as `{ "data": [...] }`. |
| `GET` | `/api/orders?limit=20` | *(Additive)* List recent sales orders for navigation. |
| `POST` | `/api/orders` | Create a sales order atomically (`201 Created`). Prices and total are read/computed on the server. |
| `GET` | `/api/orders/{id}` | Return order detail, items, status, and server-computed total. |
| `POST` | `/api/orders/{id}/cancel` | Cancel a `CREATED` order and restore stock exactly once. Returns `409` if already cancelled. |

### Example Requests & Responses

**Create Product — `POST /api/products`**
```json
{
  "sku": "KB-MECH-99",
  "name": "Compact Mechanical Keyboard",
  "price": 750000,
  "is_active": true
}
```

**Adjust Stock — `POST /api/products/1/stock`**
```json
{
  "type": "out",
  "qty": 3,
  "note": "Internal dispatch"
}
```

**Create Order — `POST /api/orders`**
```json
{
  "customer": "PT Nusantara Jaya",
  "items": [
    { "sku": "KB-MECH-01", "qty": 2 },
    { "sku": "MS-WRL-02", "qty": 1 }
  ]
}
```

**Error Envelope (e.g., `409 Conflict` on Insufficient Stock)**
```json
{
  "error": {
    "code": "INSUFFICIENT_STOCK",
    "message": "Insufficient stock for SKU PRT-THM-11: requested 5, available 3",
    "sku": "PRT-THM-11",
    "available": 3
  }
}
```

Other documented conflict codes: `DUPLICATE_SKU` (`409`), `PRODUCT_HAS_HISTORY` (`409`), `ORDER_ALREADY_CANCELLED` (`409`). Validation errors return `400` (`VALIDATION_ERROR`, `UNKNOWN_SKU`, `DUPLICATE_ORDER_SKU`, `PRODUCT_INACTIVE`, `SKU_IMMUTABLE`, `TOTAL_OVERFLOW`, `INVALID_JSON`, `INVALID_ID`).

## Transaction & Concurrency Design

1. **Order Creation (`POST /api/orders`):**
   - Runs inside a single PostgreSQL transaction.
   - Acquires row-level locks on all referenced products using `SELECT ... FROM products WHERE sku = ANY($1) ORDER BY id ASC FOR UPDATE`. Locking in deterministic primary-key order prevents AB-BA deadlocks when concurrent orders contain overlapping SKUs in different request orders.
   - Validates existence, active status, available stock, and `int64` overflow before writing any order or movement rows.
   - Uses a guarded `UPDATE products SET stock = stock - $1 WHERE id = $2 AND stock >= $1` in addition to the database `CHECK (stock >= 0)` constraint as defense in depth.
   - If any SKU is insufficient or any write fails, the transaction rolls back completely.

2. **Order Cancellation (`POST /api/orders/{id}/cancel`):**
   - Locks the target order row first via `SELECT ... FROM sales_orders WHERE id = $1 FOR UPDATE`.
   - Simultaneous cancel requests serialize on this row lock: the first commits `status = 'CANCELLED'` and restores stock + writes inbound movements; all subsequent requests observe `status = 'CANCELLED'` and receive `409 ORDER_ALREADY_CANCELLED` without mutating stock.
   - Referenced products are locked in `ORDER BY id ASC` order to stay consistent with order creation and avoid deadlocks.

3. **Stock Adjustment (`POST /api/products/{id}/stock`):**
   - Locks the product row with `FOR UPDATE`, validates `stock >= qty` on outbound movements, updates stock with the guarded update, and inserts the `stock_movements` row in the same transaction.

4. **Derivation of `last_movement_at`:**
   - `last_movement_at` is **derived directly from `stock_movements`** via `MAX(stock_movements.created_at)` grouped by `product_id` (`LEFT JOIN` on `GET /api/products` and correlated scalar lookup on single-product reads), backed by the composite index `idx_stock_movements_product_created_at (product_id, created_at DESC, id DESC)`.
   - Deriving it avoids maintaining a duplicated timestamp column on `products` that could drift out of sync across manual stock adjustments, order deductions, and order cancellations, and naturally yields `null` for products with no movement history.

## Running Tests & Build Checks

### Backend Integration & Concurrency Tests

Ensure PostgreSQL is running (`docker compose up -d --wait`). The test suite automatically creates and resets a dedicated disposable database (`stockflow_test`, leaving the development database `stockflow` untouched):

```bash
cd backend
go test -v -count=1 ./...
```

Covered scenarios include product validation, duplicate SKU conflict, immutable SKU / protected stock on update, `409 PRODUCT_HAS_HISTORY` delete guard, stock in/out and overdraw rejection, order validation & overflow guard, server-side pricing ignoring spoofed request totals, multi-item atomic rollback, 20 concurrent orders against limited stock, 16 overlapping opposite-order multi-SKU orders (deadlock safety), 10 concurrent cancellations of one order, and global summary / filter verification.

### Frontend Type-Check & Production Build

```bash
cd frontend
npm run typecheck
npm run build
```

## Known Limitations & Scope Boundaries

- **Single-tenant, unauthenticated internal tool:** Authentication/RBAC is out of scope for this vertical slice.
- **Inactive products cannot be ordered:** Attempting to order an inactive SKU returns `400 PRODUCT_INACTIVE`; only active products are listed in the Create Order SKU selector.
- **Create Order SKU dropdown cap:** The modal loads up to 100 active SKUs for selection; a larger catalog would warrant a server-backed searchable combobox.
- **Schema migrations:** Initial DDL and seed run via PostgreSQL's `/docker-entrypoint-initdb.d` on fresh volume creation; a versioned migration tool (e.g., `goose` or `golang-migrate`) would be recommended for ongoing production schema evolution.
