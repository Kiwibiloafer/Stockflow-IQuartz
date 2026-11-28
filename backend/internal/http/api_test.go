package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"stockflow/backend/internal/domain"
	httpapi "stockflow/backend/internal/http"
)

const (
	defaultDevDBURL  = "postgres://stockflow:stockflow@localhost:5432/stockflow?sslmode=disable"
	defaultTestDB    = "stockflow_test"
)

type errorEnvelope struct {
	Error struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		SKU       string `json:"sku"`
		Available *int   `json:"available"`
	} `json:"error"`
}

func resolveTestDatabaseURL(t *testing.T) string {
	t.Helper()
	if envURL := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL")); envURL != "" {
		return envURL
	}

	baseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if baseURL == "" {
		baseURL = defaultDevDBURL
	}

	parsed, err := url.Parse(baseURL)
	if err != nil {
		t.Fatalf("parse DATABASE_URL: %v", err)
	}
	parsed.Path = "/" + defaultTestDB
	return parsed.String()
}

func ensureTestDatabase(t *testing.T, testDBURL string) {
	t.Helper()

	parsed, err := url.Parse(testDBURL)
	if err != nil {
		t.Fatalf("parse test db url: %v", err)
	}
	dbName := strings.TrimPrefix(parsed.Path, "/")
	if dbName == "" || dbName == "stockflow" {
		t.Fatalf("refusing to run destructive integration tests against database %q; use a dedicated test database", dbName)
	}

	adminURL := *parsed
	adminURL.Path = "/postgres"

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, adminURL.String())
	if err != nil {
		t.Fatalf("connect to PostgreSQL admin database (%s): %v (make sure PostgreSQL is running via `docker compose up -d`)", adminURL.Redacted(), err)
	}
	defer conn.Close(ctx)

	var exists bool
	if err := conn.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)", dbName).Scan(&exists); err != nil {
		t.Fatalf("check test database existence: %v", err)
	}
	if !exists {
		if _, err := conn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{dbName}.Sanitize()); err != nil {
			t.Fatalf("create test database %s: %v", dbName, err)
		}
	}
}

func setupTestEnv(t *testing.T) (*pgxpool.Pool, *httptest.Server) {
	t.Helper()

	testDBURL := resolveTestDatabaseURL(t)
	ensureTestDatabase(t, testDBURL)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cfg, err := pgxpool.ParseConfig(testDBURL)
	if err != nil {
		t.Fatalf("parse test pool config: %v", err)
	}
	cfg.MaxConns = 30

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("connect test pool: %v", err)
	}
	t.Cleanup(pool.Close)

	migrationPath := filepath.Join("..", "..", "migrations", "001_create_tables.sql")
	migrationSQL, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read migration file %s: %v", migrationPath, err)
	}

	if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"); err != nil {
		t.Fatalf("reset test schema: %v", err)
	}
	if _, err := pool.Exec(ctx, string(migrationSQL)); err != nil {
		t.Fatalf("apply schema migration: %v", err)
	}

	server := httptest.NewServer(httpapi.NewRouter(pool))
	t.Cleanup(server.Close)

	return pool, server
}

func doJSONRequest(t *testing.T, method, targetURL string, rawBody string) (*http.Response, []byte) {
	t.Helper()
	var bodyReader *bytes.Reader
	if rawBody == "" {
		bodyReader = bytes.NewReader(nil)
	} else {
		bodyReader = bytes.NewReader([]byte(rawBody))
	}

	req, err := http.NewRequest(method, targetURL, bodyReader)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	if rawBody != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("execute request %s %s: %v", method, targetURL, err)
	}
	defer resp.Body.Close()

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(resp.Body); err != nil {
		t.Fatalf("read response body: %v", err)
	}
	return resp, buf.Bytes()
}

func createProductHelper(t *testing.T, serverURL, sku, name string, price int64, isActive bool) domain.Product {
	t.Helper()
	payload := fmt.Sprintf(`{"sku":%q,"name":%q,"price":%d,"is_active":%t}`, sku, name, price, isActive)
	resp, body := doJSONRequest(t, http.MethodPost, serverURL+"/api/products", payload)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create product %s: expected 201, got %d: %s", sku, resp.StatusCode, string(body))
	}
	var p domain.Product
	if err := json.Unmarshal(body, &p); err != nil {
		t.Fatalf("unmarshal created product: %v", err)
	}
	return p
}

func adjustStockHelper(t *testing.T, serverURL string, productID int64, adjType string, qty int, note string) domain.AdjustStockResult {
	t.Helper()
	payload := fmt.Sprintf(`{"type":%q,"qty":%d,"note":%q}`, adjType, qty, note)
	resp, body := doJSONRequest(t, http.MethodPost, fmt.Sprintf("%s/api/products/%d/stock", serverURL, productID), payload)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("adjust stock product %d: expected 200, got %d: %s", productID, resp.StatusCode, string(body))
	}
	var res domain.AdjustStockResult
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatalf("unmarshal adjust result: %v", err)
	}
	return res
}

func TestProductCRUDValidationAndHistoryProtection(t *testing.T) {
	_, srv := setupTestEnv(t)

	// Validation errors on create
	badPayloads := []string{
		`{"sku":"   ","name":"Mouse","price":10000}`,
		`{"sku":"SKU-1","name":"   ","price":10000}`,
		`{"sku":"SKU-1","name":"Mouse","price":-1}`,
		`{"sku":"SKU-1","name":"Mouse","price":12.5}`,
		`{"sku":"SKU-1","name":"Mouse"}`,
	}
	for _, p := range badPayloads {
		resp, body := doJSONRequest(t, http.MethodPost, srv.URL+"/api/products", p)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 for payload %s, got %d: %s", p, resp.StatusCode, string(body))
		}
	}

	// Valid create
	created := createProductHelper(t, srv.URL, "SKU-CLEAN-1", "Clean Item", 50000, true)
	if created.Stock != 0 || created.LastMovementAt != nil {
		t.Fatalf("expected stock=0 and last_movement_at=nil, got stock=%d last=%v", created.Stock, created.LastMovementAt)
	}

	// Duplicate SKU -> 409 DUPLICATE_SKU
	resp, body := doJSONRequest(t, http.MethodPost, srv.URL+"/api/products", `{"sku":"SKU-CLEAN-1","name":"Dup","price":50000}`)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate SKU, got %d: %s", resp.StatusCode, string(body))
	}
	var env errorEnvelope
	_ = json.Unmarshal(body, &env)
	if env.Error.Code != domain.CodeDuplicateSKU {
		t.Fatalf("expected %s, got %s", domain.CodeDuplicateSKU, env.Error.Code)
	}

	// Update missing ID -> 404 (even when optional is_active is omitted)
	resp, _ = doJSONRequest(t, http.MethodPut, srv.URL+"/api/products/999999", `{"name":"Missing","price":1000}`)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for missing product update, got %d", resp.StatusCode)
	}

	// Update cannot change SKU or overwrite stock
	resp, body = doJSONRequest(t, http.MethodPut, fmt.Sprintf("%s/api/products/%d", srv.URL, created.ID), `{"sku":"SKU-CHANGED","name":"Updated","price":60000,"is_active":true}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 when changing SKU, got %d: %s", resp.StatusCode, string(body))
	}
	resp, body = doJSONRequest(t, http.MethodPut, fmt.Sprintf("%s/api/products/%d", srv.URL, created.ID), `{"name":"Updated","price":60000,"is_active":true,"stock":99}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 when setting stock via PUT, got %d: %s", resp.StatusCode, string(body))
	}

	// Valid update omitting is_active preserves existing active status
	resp, body = doJSONRequest(t, http.MethodPut, fmt.Sprintf("%s/api/products/%d", srv.URL, created.ID), `{"name":"Clean Item v1.5","price":52000}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on update omitting is_active, got %d: %s", resp.StatusCode, string(body))
	}
	var partialUpdated domain.Product
	_ = json.Unmarshal(body, &partialUpdated)
	if !partialUpdated.IsActive || partialUpdated.Name != "Clean Item v1.5" {
		t.Fatalf("expected is_active preserved as true, got %+v", partialUpdated)
	}

	// Valid update toggling is_active
	resp, body = doJSONRequest(t, http.MethodPut, fmt.Sprintf("%s/api/products/%d", srv.URL, created.ID), `{"name":"Clean Item v2","price":55000,"is_active":false}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on update, got %d: %s", resp.StatusCode, string(body))
	}

	// Delete without history -> 204
	resp, body = doJSONRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/products/%d", srv.URL, created.ID), "")
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 deleting product without history, got %d: %s", resp.StatusCode, string(body))
	}

	// Product with movement history cannot be deleted -> 409 PRODUCT_HAS_HISTORY
	withMov := createProductHelper(t, srv.URL, "SKU-HIST-1", "Tracked Item", 75000, true)
	adjustStockHelper(t, srv.URL, withMov.ID, "in", 5, "Initial receipt")

	resp, body = doJSONRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/products/%d", srv.URL, withMov.ID), "")
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 deleting product with movements, got %d: %s", resp.StatusCode, string(body))
	}
	env = errorEnvelope{}
	_ = json.Unmarshal(body, &env)
	if env.Error.Code != domain.CodeProductHasHistory {
		t.Fatalf("expected %s, got %s", domain.CodeProductHasHistory, env.Error.Code)
	}
}

func TestStockAdjustmentAndInsufficientStock(t *testing.T) {
	_, srv := setupTestEnv(t)

	prod := createProductHelper(t, srv.URL, "SKU-STK-1", "Cable", 25000, true)

	// Stock-in increases stock and writes 1 movement
	inRes := adjustStockHelper(t, srv.URL, prod.ID, "in", 10, "Restock")
	if inRes.Product.Stock != 10 || inRes.Movement.Type != "in" || inRes.Movement.Qty != 10 {
		t.Fatalf("unexpected stock-in result: %+v", inRes)
	}

	// Stock-out decreases stock and writes 1 movement
	outRes := adjustStockHelper(t, srv.URL, prod.ID, "out", 4, "Manual issue")
	if outRes.Product.Stock != 6 || outRes.Movement.Type != "out" || outRes.Movement.Qty != 4 {
		t.Fatalf("unexpected stock-out result: %+v", outRes)
	}

	// Stock-out beyond available -> 409 INSUFFICIENT_STOCK with available=6 and no new movement
	resp, body := doJSONRequest(t, http.MethodPost, fmt.Sprintf("%s/api/products/%d/stock", srv.URL, prod.ID), `{"type":"out","qty":7,"note":"Too many"}`)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 for overdraw, got %d: %s", resp.StatusCode, string(body))
	}
	var env errorEnvelope
	_ = json.Unmarshal(body, &env)
	if env.Error.Code != domain.CodeInsufficientStock || env.Error.Available == nil || *env.Error.Available != 6 || env.Error.SKU != "SKU-STK-1" {
		t.Fatalf("unexpected insufficient stock error envelope: %s", string(body))
	}

	// Verify movements count is still exactly 2, newest first
	resp, body = doJSONRequest(t, http.MethodGet, fmt.Sprintf("%s/api/products/%d/movements", srv.URL, prod.ID), "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 listing movements, got %d", resp.StatusCode)
	}
	var movResp struct {
		Data []domain.StockMovement `json:"data"`
	}
	if err := json.Unmarshal(body, &movResp); err != nil {
		t.Fatalf("unmarshal movements: %v", err)
	}
	if len(movResp.Data) != 2 {
		t.Fatalf("expected 2 movements after failed stock-out, got %d", len(movResp.Data))
	}
	if movResp.Data[0].Type != "out" || movResp.Data[1].Type != "in" {
		t.Fatalf("expected newest-first movement ordering, got %+v", movResp.Data)
	}
}

func TestOrderValidationPricingRollbackAndCancellation(t *testing.T) {
	pool, srv := setupTestEnv(t)

	p1 := createProductHelper(t, srv.URL, "SKU-A", "Item A", 100000, true)
	p2 := createProductHelper(t, srv.URL, "SKU-B", "Item B", 250000, true)
	inactive := createProductHelper(t, srv.URL, "SKU-OFF", "Inactive Item", 50000, false)
	expensive := createProductHelper(t, srv.URL, "SKU-HUGE", "Huge Price Item", math.MaxInt64/2, true)

	adjustStockHelper(t, srv.URL, p1.ID, "in", 10, "init")
	adjustStockHelper(t, srv.URL, p2.ID, "in", 3, "init")
	adjustStockHelper(t, srv.URL, inactive.ID, "in", 10, "init")
	adjustStockHelper(t, srv.URL, expensive.ID, "in", 10, "init")

	// Validation: empty items, blank customer, unknown SKU, duplicate SKU, qty <= 0, inactive SKU, overflow
	invalidOrders := []string{
		`{"customer":"Alice","items":[]}`,
		`{"customer":"   ","items":[{"sku":"SKU-A","qty":1}]}`,
		`{"customer":"Alice","items":[{"sku":"UNKNOWN","qty":1}]}`,
		`{"customer":"Alice","items":[{"sku":"SKU-A","qty":1},{"sku":"SKU-A","qty":2}]}`,
		`{"customer":"Alice","items":[{"sku":"SKU-A","qty":0}]}`,
		`{"customer":"Alice","items":[{"sku":"SKU-A","qty":-2}]}`,
		`{"customer":"Alice","items":[{"sku":"SKU-OFF","qty":1}]}`,
		`{"customer":"Alice","items":[{"sku":"SKU-HUGE","qty":3}]}`,
	}
	for _, payload := range invalidOrders {
		resp, body := doJSONRequest(t, http.MethodPost, srv.URL+"/api/orders", payload)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 for %s, got %d: %s", payload, resp.StatusCode, string(body))
		}
	}

	// Atomic rollback test: SKU-A has enough stock (10 >= 4), SKU-B does NOT (3 < 5)
	resp, body := doJSONRequest(t, http.MethodPost, srv.URL+"/api/orders", `{
		"customer":"Rollback Customer",
		"items":[
			{"sku":"SKU-A","qty":4},
			{"sku":"SKU-B","qty":5}
		]
	}`)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 for partial insufficient stock, got %d: %s", resp.StatusCode, string(body))
	}
	var env errorEnvelope
	_ = json.Unmarshal(body, &env)
	if env.Error.Code != domain.CodeInsufficientStock || env.Error.SKU != "SKU-B" || env.Error.Available == nil || *env.Error.Available != 3 {
		t.Fatalf("expected SKU-B available=3 error, got: %s", string(body))
	}

	// Confirm zero partial mutation in DB
	var stockA, stockB, orderCount, movementCount int
	_ = pool.QueryRow(context.Background(), "SELECT stock FROM products WHERE sku = 'SKU-A'").Scan(&stockA)
	_ = pool.QueryRow(context.Background(), "SELECT stock FROM products WHERE sku = 'SKU-B'").Scan(&stockB)
	_ = pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM sales_orders").Scan(&orderCount)
	_ = pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM stock_movements WHERE product_id IN ($1,$2)", p1.ID, p2.ID).Scan(&movementCount)
	if stockA != 10 || stockB != 3 || orderCount != 0 || movementCount != 2 {
		t.Fatalf("rollback failed: stockA=%d stockB=%d orders=%d movements=%d", stockA, stockB, orderCount, movementCount)
	}

	// Successful multi-item order ignoring spoofed client unit_price & total
	resp, body = doJSONRequest(t, http.MethodPost, srv.URL+"/api/orders", `{
		"customer":"PT Nusantara",
		"total":1,
		"items":[
			{"sku":"SKU-A","qty":3,"unit_price":1},
			{"sku":"SKU-B","qty":2,"unit_price":1}
		]
	}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 creating valid order, got %d: %s", resp.StatusCode, string(body))
	}
	var order domain.Order
	if err := json.Unmarshal(body, &order); err != nil {
		t.Fatalf("unmarshal order: %v", err)
	}
	expectedTotal := int64(3*100000 + 2*250000) // 800,000
	if order.Customer != "PT Nusantara" || order.Total != expectedTotal || order.Status != domain.OrderStatusCreated || len(order.Items) != 2 {
		t.Fatalf("unexpected order response: %+v", order)
	}
	if order.Items[0].UnitPrice != 100000 || order.Items[1].UnitPrice != 250000 {
		t.Fatalf("expected DB unit prices, got %+v", order.Items)
	}

	// Verify stock decremented and outbound movements recorded
	_ = pool.QueryRow(context.Background(), "SELECT stock FROM products WHERE sku = 'SKU-A'").Scan(&stockA)
	_ = pool.QueryRow(context.Background(), "SELECT stock FROM products WHERE sku = 'SKU-B'").Scan(&stockB)
	if stockA != 7 || stockB != 1 {
		t.Fatalf("expected stockA=7 stockB=1 after order, got %d, %d", stockA, stockB)
	}

	// Cancel order -> restores stock once and sets status CANCELLED
	resp, body = doJSONRequest(t, http.MethodPost, fmt.Sprintf("%s/api/orders/%d/cancel", srv.URL, order.ID), "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 cancelling order, got %d: %s", resp.StatusCode, string(body))
	}
	var cancelled domain.Order
	_ = json.Unmarshal(body, &cancelled)
	if cancelled.Status != domain.OrderStatusCancelled || cancelled.CancelledAt == nil {
		t.Fatalf("expected CANCELLED with cancelled_at, got %+v", cancelled)
	}

	_ = pool.QueryRow(context.Background(), "SELECT stock FROM products WHERE sku = 'SKU-A'").Scan(&stockA)
	_ = pool.QueryRow(context.Background(), "SELECT stock FROM products WHERE sku = 'SKU-B'").Scan(&stockB)
	if stockA != 10 || stockB != 3 {
		t.Fatalf("expected restored stockA=10 stockB=3, got %d, %d", stockA, stockB)
	}

	// Repeated cancellation -> 409 and stock unchanged
	resp, body = doJSONRequest(t, http.MethodPost, fmt.Sprintf("%s/api/orders/%d/cancel", srv.URL, order.ID), "")
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 on repeated cancellation, got %d: %s", resp.StatusCode, string(body))
	}
	_ = pool.QueryRow(context.Background(), "SELECT stock FROM products WHERE sku = 'SKU-A'").Scan(&stockA)
	_ = pool.QueryRow(context.Background(), "SELECT stock FROM products WHERE sku = 'SKU-B'").Scan(&stockB)
	if stockA != 10 || stockB != 3 {
		t.Fatalf("repeated cancellation mutated stock: stockA=%d stockB=%d", stockA, stockB)
	}
}

func TestConcurrentOrdersNeverOversellAndNeverDeadlock(t *testing.T) {
	pool, srv := setupTestEnv(t)

	// Part 1: 20 concurrent orders requesting 3 units each against starting stock of 10.
	// Exactly 3 orders should succeed (9 units deducted), leaving stock = 1.
	hot := createProductHelper(t, srv.URL, "SKU-HOT", "Hot Item", 100000, true)
	adjustStockHelper(t, srv.URL, hot.ID, "in", 10, "Initial stock")

	const workers = 20
	var succeeded atomic.Int32
	var conflicted atomic.Int32
	var unexpected atomic.Int32

	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			payload := fmt.Sprintf(`{"customer":"Buyer %d","items":[{"sku":"SKU-HOT","qty":3}]}`, idx)
			resp, _ := doJSONRequest(t, http.MethodPost, srv.URL+"/api/orders", payload)
			switch resp.StatusCode {
			case http.StatusCreated:
				succeeded.Add(1)
			case http.StatusConflict:
				conflicted.Add(1)
			default:
				unexpected.Add(1)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if unexpected.Load() != 0 {
		t.Fatalf("got %d unexpected status codes during concurrent order test", unexpected.Load())
	}
	if succeeded.Load() != 3 || conflicted.Load() != 17 {
		t.Fatalf("expected 3 succeeded and 17 conflicted, got %d succeeded and %d conflicted", succeeded.Load(), conflicted.Load())
	}

	var finalStock int
	_ = pool.QueryRow(context.Background(), "SELECT stock FROM products WHERE id = $1", hot.ID).Scan(&finalStock)
	if finalStock != 1 {
		t.Fatalf("expected final stock = 1, got %d", finalStock)
	}

	var totalOut int
	_ = pool.QueryRow(context.Background(), "SELECT COALESCE(SUM(qty), 0) FROM stock_movements WHERE product_id = $1 AND type = 'out'", hot.ID).Scan(&totalOut)
	if totalOut != 9 {
		t.Fatalf("expected total outbound movements = 9, got %d", totalOut)
	}

	// Part 2: Overlapping multi-SKU orders in opposite item orders [X, Y] vs [Y, X] -> no deadlocks.
	px := createProductHelper(t, srv.URL, "SKU-X", "Item X", 50000, true)
	py := createProductHelper(t, srv.URL, "SKU-Y", "Item Y", 60000, true)
	adjustStockHelper(t, srv.URL, px.ID, "in", 12, "init")
	adjustStockHelper(t, srv.URL, py.ID, "in", 12, "init")

	var multiOK atomic.Int32
	var multiErr atomic.Int32
	startMulti := make(chan struct{})
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-startMulti
			var payload string
			if idx%2 == 0 {
				payload = fmt.Sprintf(`{"customer":"XY %d","items":[{"sku":"SKU-X","qty":2},{"sku":"SKU-Y","qty":2}]}`, idx)
			} else {
				payload = fmt.Sprintf(`{"customer":"YX %d","items":[{"sku":"SKU-Y","qty":2},{"sku":"SKU-X","qty":2}]}`, idx)
			}
			resp, _ := doJSONRequest(t, http.MethodPost, srv.URL+"/api/orders", payload)
			if resp.StatusCode == http.StatusCreated {
				multiOK.Add(1)
			} else if resp.StatusCode != http.StatusConflict {
				multiErr.Add(1)
			}
		}(i)
	}
	close(startMulti)
	wg.Wait()

	if multiErr.Load() != 0 {
		t.Fatalf("got %d unexpected errors (possible deadlock) in overlapping multi-SKU orders", multiErr.Load())
	}
	if multiOK.Load() != 6 {
		t.Fatalf("expected exactly 6 successful overlapping orders (12/2), got %d", multiOK.Load())
	}

	var sx, sy int
	_ = pool.QueryRow(context.Background(), "SELECT stock FROM products WHERE id = $1", px.ID).Scan(&sx)
	_ = pool.QueryRow(context.Background(), "SELECT stock FROM products WHERE id = $1", py.ID).Scan(&sy)
	if sx != 0 || sy != 0 {
		t.Fatalf("expected final stock X=0, Y=0, got X=%d, Y=%d", sx, sy)
	}
}

func TestConcurrentCancellationRestoresStockExactlyOnce(t *testing.T) {
	pool, srv := setupTestEnv(t)

	p := createProductHelper(t, srv.URL, "SKU-CXL", "Cancellable", 80000, true)
	adjustStockHelper(t, srv.URL, p.ID, "in", 10, "init")

	resp, body := doJSONRequest(t, http.MethodPost, srv.URL+"/api/orders", `{"customer":"Cancel Race","items":[{"sku":"SKU-CXL","qty":4}]}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create order failed: %d %s", resp.StatusCode, string(body))
	}
	var order domain.Order
	_ = json.Unmarshal(body, &order)

	const callers = 10
	var okCount atomic.Int32
	var conflictCount atomic.Int32
	var otherCount atomic.Int32

	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			r, _ := doJSONRequest(t, http.MethodPost, fmt.Sprintf("%s/api/orders/%d/cancel", srv.URL, order.ID), "")
			switch r.StatusCode {
			case http.StatusOK:
				okCount.Add(1)
			case http.StatusConflict:
				conflictCount.Add(1)
			default:
				otherCount.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()

	if otherCount.Load() != 0 || okCount.Load() != 1 || conflictCount.Load() != callers-1 {
		t.Fatalf("expected 1 ok and %d conflicts, got ok=%d conflict=%d other=%d", callers-1, okCount.Load(), conflictCount.Load(), otherCount.Load())
	}

	var stockAfter int
	_ = pool.QueryRow(context.Background(), "SELECT stock FROM products WHERE id = $1", p.ID).Scan(&stockAfter)
	if stockAfter != 10 {
		t.Fatalf("expected stock restored exactly once to 10, got %d", stockAfter)
	}
}

func TestSummaryFiltersAndSearch(t *testing.T) {
	_, srv := setupTestEnv(t)

	p1 := createProductHelper(t, srv.URL, "ACT-HIGH", "Active High Stock", 100000, true)
	p2 := createProductHelper(t, srv.URL, "ACT-LOW", "Active Low Stock", 200000, true)
	p3 := createProductHelper(t, srv.URL, "INACT-1", "Inactive Item", 50000, false)

	adjustStockHelper(t, srv.URL, p1.ID, "in", 20, "init")
	adjustStockHelper(t, srv.URL, p2.ID, "in", 5, "init")
	adjustStockHelper(t, srv.URL, p3.ID, "in", 10, "init")

	// Global summary: total=3, active=2, low_stock (<=10)=2 (p2=5, p3=10), value = 20*100k + 5*200k + 10*50k = 3,500,000
	resp, body := doJSONRequest(t, http.MethodGet, srv.URL+"/api/summary", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for summary, got %d: %s", resp.StatusCode, string(body))
	}
	var summary domain.InventorySummary
	_ = json.Unmarshal(body, &summary)
	if summary.TotalProducts != 3 || summary.ActiveProducts != 2 || summary.LowStockProducts != 2 || summary.TotalStockValue != 3500000 {
		t.Fatalf("unexpected summary: %+v", summary)
	}

	// Filter low_stock with limit=1 must report total=2 (not 1)
	resp, body = doJSONRequest(t, http.MethodGet, srv.URL+"/api/products?status=low_stock&page=1&limit=1", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for low_stock filter, got %d", resp.StatusCode)
	}
	var list domain.ProductListResult
	_ = json.Unmarshal(body, &list)
	if list.Total != 2 || len(list.Data) != 1 {
		t.Fatalf("expected total=2 and 1 page item, got total=%d len=%d", list.Total, len(list.Data))
	}

	// Search by SKU substring
	resp, body = doJSONRequest(t, http.MethodGet, srv.URL+"/api/products?search=ACT-LOW", "")
	_ = json.Unmarshal(body, &list)
	if list.Total != 1 || len(list.Data) != 1 || list.Data[0].SKU != "ACT-LOW" {
		t.Fatalf("unexpected search result: %+v", list)
	}
}
