-- StockFlow initial schema
-- Monetary values (price, unit_price, total) are stored as integer IDR.

CREATE TABLE IF NOT EXISTS products (
    id          BIGSERIAL PRIMARY KEY,
    sku         TEXT NOT NULL UNIQUE CHECK (length(btrim(sku)) > 0),
    name        TEXT NOT NULL CHECK (length(btrim(name)) > 0),
    price       BIGINT NOT NULL CHECK (price >= 0),
    stock       INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0),
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS stock_movements (
    id          BIGSERIAL PRIMARY KEY,
    product_id  BIGINT NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    type        TEXT NOT NULL CHECK (type IN ('in', 'out')),
    qty         INTEGER NOT NULL CHECK (qty > 0),
    note        TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sales_orders (
    id            BIGSERIAL PRIMARY KEY,
    customer_name TEXT NOT NULL CHECK (length(btrim(customer_name)) > 0),
    status        TEXT NOT NULL DEFAULT 'CREATED' CHECK (status IN ('CREATED', 'CANCELLED')),
    total         BIGINT NOT NULL CHECK (total >= 0),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    cancelled_at  TIMESTAMPTZ NULL,
    CONSTRAINT chk_sales_orders_cancelled_state CHECK (
        (status = 'CREATED' AND cancelled_at IS NULL) OR
        (status = 'CANCELLED' AND cancelled_at IS NOT NULL)
    )
);

CREATE TABLE IF NOT EXISTS sales_order_items (
    id          BIGSERIAL PRIMARY KEY,
    order_id    BIGINT NOT NULL REFERENCES sales_orders(id) ON DELETE RESTRICT,
    sku         TEXT NOT NULL REFERENCES products(sku) ON DELETE RESTRICT,
    qty         INTEGER NOT NULL CHECK (qty > 0),
    unit_price  BIGINT NOT NULL CHECK (unit_price >= 0),
    CONSTRAINT uq_sales_order_items_order_sku UNIQUE (order_id, sku)
);

-- Indexes aligned with query patterns
CREATE INDEX IF NOT EXISTS idx_stock_movements_product_created_at
    ON stock_movements (product_id, created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_sales_order_items_order_id
    ON sales_order_items (order_id);

CREATE INDEX IF NOT EXISTS idx_sales_order_items_sku
    ON sales_order_items (sku);

CREATE INDEX IF NOT EXISTS idx_sales_orders_created_at
    ON sales_orders (created_at DESC, id DESC);
