import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client";
import { getErrorMessage } from "../api/errors";
import type {
  AdjustStockResponse,
  InventorySummary,
  Order,
  OrderSummary,
  Product,
  ProductStatusFilter,
} from "../api/types";
import { ConfirmDialog } from "../components/ConfirmDialog";
import { CreateOrderModal } from "../features/orders/CreateOrderModal";
import { OrderDetailModal } from "../features/orders/OrderDetailModal";
import { RecentOrdersPanel } from "../features/orders/RecentOrdersPanel";
import { AdjustStockModal } from "../features/products/AdjustStockModal";
import { MovementsModal } from "../features/products/MovementsModal";
import { ProductFormModal } from "../features/products/ProductFormModal";
import { ProductTable } from "../features/products/ProductTable";
import { SummaryCards } from "../features/products/SummaryCards";
import { useDebounce } from "../hooks/useDebounce";
import { formatIDR } from "../utils/format";

const PAGE_LIMIT = 10;

const STATUS_OPTIONS: Array<{ value: ProductStatusFilter; label: string }> = [
  { value: "all", label: "All" },
  { value: "active", label: "Active" },
  { value: "inactive", label: "Inactive" },
  { value: "low_stock", label: "Low stock (<= 10)" },
];

type ActiveTab = "products" | "orders";

export function InventoryPage() {
  const [activeTab, setActiveTab] = useState<ActiveTab>("products");

  // Filter & pagination state (page automatically resets to 1 when queryKey changes)
  const [searchInput, setSearchInput] = useState("");
  const debouncedSearch = useDebounce(searchInput, 300);
  const [statusFilter, setStatusFilter] = useState<ProductStatusFilter>("all");
  const queryKey = `${debouncedSearch.trim()}|${statusFilter}`;
  const [pageState, setPageState] = useState<{ key: string; page: number }>({
    key: queryKey,
    page: 1,
  });
  const currentPage = pageState.key === queryKey ? pageState.page : 1;

  // Server data states
  const [summary, setSummary] = useState<InventorySummary | null>(null);
  const [summaryLoading, setSummaryLoading] = useState(true);
  const [summaryError, setSummaryError] = useState<string | null>(null);

  const [products, setProducts] = useState<Product[]>([]);
  const [productsTotal, setProductsTotal] = useState(0);
  const [productsLoading, setProductsLoading] = useState(true);
  const [productsError, setProductsError] = useState<string | null>(null);

  const [recentOrders, setRecentOrders] = useState<OrderSummary[]>([]);
  const [ordersLoading, setOrdersLoading] = useState(true);
  const [ordersError, setOrdersError] = useState<string | null>(null);

  // Refresh counters
  const [refreshTick, setRefreshTick] = useState(0);
  const [movementsRefreshKey, setMovementsRefreshKey] = useState(0);

  // Feedback banner
  const [flashMessage, setFlashMessage] = useState<string | null>(null);

  // Active modals
  const [productFormState, setProductFormState] = useState<
    { mode: "create" } | { mode: "edit"; product: Product } | null
  >(null);
  const [adjustProduct, setAdjustProduct] = useState<Product | null>(null);
  const [movementsProduct, setMovementsProduct] = useState<Product | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<Product | null>(null);
  const [deleting, setDeleting] = useState(false);
  const [deleteError, setDeleteError] = useState<string | null>(null);

  const [createOrderOpen, setCreateOrderOpen] = useState(false);
  const [orderDetailState, setOrderDetailState] = useState<{
    orderId: number;
    initialOrder?: Order;
  } | null>(null);

  const fetchSummary = useCallback(async (signal?: AbortSignal) => {
    setSummaryLoading(true);
    setSummaryError(null);
    try {
      const data = await api.getSummary(signal);
      setSummary(data);
    } catch (err: unknown) {
      if (signal?.aborted) return;
      setSummaryError(getErrorMessage(err, "Failed to fetch inventory summary."));
    } finally {
      if (!signal?.aborted) {
        setSummaryLoading(false);
      }
    }
  }, []);

  const fetchProducts = useCallback(
    async (signal?: AbortSignal) => {
      setProductsLoading(true);
      setProductsError(null);
      try {
        const res = await api.listProducts(
          {
            search: debouncedSearch,
            status: statusFilter,
            page: currentPage,
            limit: PAGE_LIMIT,
          },
          signal
        );
        setProducts(res.data);
        setProductsTotal(res.total);
      } catch (err: unknown) {
        if (signal?.aborted) return;
        setProductsError(getErrorMessage(err, "Failed to fetch products."));
      } finally {
        if (!signal?.aborted) {
          setProductsLoading(false);
        }
      }
    },
    [debouncedSearch, statusFilter, currentPage]
  );

  const fetchRecentOrders = useCallback(async (signal?: AbortSignal) => {
    setOrdersLoading(true);
    setOrdersError(null);
    try {
      const res = await api.listRecentOrders(25, signal);
      setRecentOrders(res.data);
    } catch (err: unknown) {
      if (signal?.aborted) return;
      setOrdersError(getErrorMessage(err, "Failed to fetch recent orders."));
    } finally {
      if (!signal?.aborted) {
        setOrdersLoading(false);
      }
    }
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    void fetchSummary(controller.signal);
    return () => controller.abort();
  }, [fetchSummary, refreshTick]);

  useEffect(() => {
    const controller = new AbortController();
    void fetchProducts(controller.signal);
    return () => controller.abort();
  }, [fetchProducts, refreshTick]);

  useEffect(() => {
    const controller = new AbortController();
    void fetchRecentOrders(controller.signal);
    return () => controller.abort();
  }, [fetchRecentOrders, refreshTick]);

  const triggerGlobalRefresh = () => {
    setRefreshTick((n) => n + 1);
  };

  const handleSelectFilter = (next: ProductStatusFilter) => {
    setStatusFilter(next);
    setPageState({ key: `${debouncedSearch.trim()}|${next}`, page: 1 });
    setActiveTab("products");
  };

  const handlePageChange = (nextPage: number) => {
    setPageState({ key: queryKey, page: nextPage });
  };

  const handleClearFilters = () => {
    setSearchInput("");
    setStatusFilter("all");
    setPageState({ key: "|all", page: 1 });
  };

  const handleProductSaved = (saved: Product, mode: "create" | "edit") => {
    setProductFormState(null);
    setFlashMessage(
      mode === "create"
        ? `Created product ${saved.sku} (${saved.name}).`
        : `Updated product ${saved.sku}.`
    );
    if (mode === "create") {
      setPageState({ key: queryKey, page: 1 });
    }
    triggerGlobalRefresh();
  };

  const handleStockAdjusted = (result: AdjustStockResponse) => {
    setAdjustProduct(null);
    const direction = result.movement.type === "in" ? "added" : "removed";
    setFlashMessage(
      `Stock ${direction} (${result.movement.qty}) for ${result.product.sku}. Current stock: ${result.product.stock}.`
    );
    if (movementsProduct && movementsProduct.id === result.product.id) {
      setMovementsProduct(result.product);
      setMovementsRefreshKey((n) => n + 1);
    }
    triggerGlobalRefresh();
  };

  const handleConfirmDelete = async () => {
    if (!deleteTarget) return;
    setDeleting(true);
    setDeleteError(null);
    try {
      await api.deleteProduct(deleteTarget.id);
      const deletedSku = deleteTarget.sku;
      setDeleteTarget(null);
      setFlashMessage(`Deleted product ${deletedSku}.`);
      if (products.length === 1 && currentPage > 1) {
        setPageState({ key: queryKey, page: currentPage - 1 });
      }
      triggerGlobalRefresh();
    } catch (err: unknown) {
      setDeleteError(getErrorMessage(err, "Failed to delete product."));
    } finally {
      setDeleting(false);
    }
  };

  const handleOrderCreated = (order: Order) => {
    setCreateOrderOpen(false);
    setOrderDetailState({ orderId: order.id, initialOrder: order });
    setFlashMessage(
      `Sales Order #${order.id} created for ${order.customer_name} — server total ${formatIDR(
        order.total
      )}.`
    );
    triggerGlobalRefresh();
  };

  const handleOrderCancelled = (order: Order) => {
    setFlashMessage(`Sales Order #${order.id} cancelled and stock restored.`);
    triggerGlobalRefresh();
  };

  const hasActiveFilters = searchInput.trim() !== "" || statusFilter !== "all";

  return (
    <div className="app-shell">
      <header className="topbar">
        <div className="topbar__inner">
          <div className="brand">
            <h1 className="brand__title">StockFlow</h1>
            <span className="brand__subtitle">Inventory &amp; Sales Operations</span>
          </div>

          <div className="topbar__actions">
            <button
              type="button"
              className="btn btn--secondary"
              onClick={() => setCreateOrderOpen(true)}
            >
              Create Order
            </button>
            <button
              type="button"
              className="btn btn--primary"
              onClick={() => setProductFormState({ mode: "create" })}
            >
              Add Product
            </button>
          </div>
        </div>
      </header>

      <main className="main-content">
        {flashMessage && (
          <div className="alert alert--success section-block" role="status">
            <div className="alert__content">
              <div className="alert__title">{flashMessage}</div>
            </div>
            <div className="alert__actions">
              <button
                type="button"
                className="btn btn--ghost btn--sm"
                onClick={() => setFlashMessage(null)}
              >
                Dismiss
              </button>
            </div>
          </div>
        )}

        <SummaryCards
          summary={summary}
          loading={summaryLoading}
          error={summaryError}
          activeFilter={activeTab === "products" ? statusFilter : "all"}
          onRetry={() => void fetchSummary()}
          onSelectFilter={handleSelectFilter}
        />

        <nav className="tabs" aria-label="Workspace sections">
          <button
            type="button"
            className={`tabs__item ${activeTab === "products" ? "tabs__item--active" : ""}`}
            onClick={() => setActiveTab("products")}
          >
            Products
            {summary && <span className="tabs__count tabular-nums">{summary.total_products}</span>}
          </button>
          <button
            type="button"
            className={`tabs__item ${activeTab === "orders" ? "tabs__item--active" : ""}`}
            onClick={() => setActiveTab("orders")}
          >
            Orders
            <span className="tabs__count tabular-nums">{recentOrders.length}</span>
          </button>
        </nav>

        {activeTab === "products" ? (
          <section className="panel" aria-label="Product catalog">
            <div className="panel-toolbar">
              <div className="search-box">
                <label htmlFor="product-search" className="sr-only">
                  Search products by SKU or name
                </label>
                <input
                  id="product-search"
                  type="search"
                  className="input"
                  placeholder="Search by SKU or product name..."
                  value={searchInput}
                  onChange={(e) => setSearchInput(e.target.value)}
                />
              </div>

              <div className="filter-group" role="group" aria-label="Filter products by status">
                {STATUS_OPTIONS.map((opt) => (
                  <button
                    key={opt.value}
                    type="button"
                    className={`filter-pill ${
                      statusFilter === opt.value ? "filter-pill--active" : ""
                    }`}
                    onClick={() => handleSelectFilter(opt.value)}
                  >
                    {opt.label}
                  </button>
                ))}
              </div>
            </div>

            <ProductTable
              products={products}
              loading={productsLoading}
              error={productsError}
              page={currentPage}
              limit={PAGE_LIMIT}
              total={productsTotal}
              hasActiveFilters={hasActiveFilters}
              onRetry={() => void fetchProducts()}
              onClearFilters={handleClearFilters}
              onPageChange={handlePageChange}
              onAdjustStock={(p) => setAdjustProduct(p)}
              onViewMovements={(p) => setMovementsProduct(p)}
              onEdit={(p) => setProductFormState({ mode: "edit", product: p })}
              onDelete={(p) => {
                setDeleteError(null);
                setDeleteTarget(p);
              }}
            />
          </section>
        ) : (
          <RecentOrdersPanel
            orders={recentOrders}
            loading={ordersLoading}
            error={ordersError}
            onRetry={() => void fetchRecentOrders()}
            onOpenOrder={(orderId) => setOrderDetailState({ orderId })}
            onCreateOrder={() => setCreateOrderOpen(true)}
          />
        )}
      </main>

      {productFormState && (
        <ProductFormModal
          mode={productFormState.mode}
          product={productFormState.mode === "edit" ? productFormState.product : undefined}
          onClose={() => setProductFormState(null)}
          onSaved={handleProductSaved}
        />
      )}

      {adjustProduct && (
        <AdjustStockModal
          product={adjustProduct}
          onClose={() => setAdjustProduct(null)}
          onAdjusted={handleStockAdjusted}
        />
      )}

      {movementsProduct && (
        <MovementsModal
          product={movementsProduct}
          refreshKey={movementsRefreshKey}
          onClose={() => setMovementsProduct(null)}
          onOpenAdjust={(p) => setAdjustProduct(p)}
        />
      )}

      {deleteTarget && (
        <ConfirmDialog
          title={`Delete ${deleteTarget.sku}?`}
          description={`Are you sure you want to permanently remove "${deleteTarget.name}" (${deleteTarget.sku})? Products with movement or sales order history cannot be deleted.`}
          confirmLabel="Delete Product"
          confirmTone="danger"
          busy={deleting}
          error={deleteError}
          onConfirm={() => void handleConfirmDelete()}
          onCancel={() => {
            setDeleteTarget(null);
            setDeleteError(null);
          }}
        />
      )}

      {createOrderOpen && (
        <CreateOrderModal
          onClose={() => setCreateOrderOpen(false)}
          onCreated={handleOrderCreated}
        />
      )}

      {orderDetailState && (
        <OrderDetailModal
          orderId={orderDetailState.orderId}
          initialOrder={orderDetailState.initialOrder}
          onClose={() => setOrderDetailState(null)}
          onOrderCancelled={handleOrderCancelled}
        />
      )}
    </div>
  );
}
