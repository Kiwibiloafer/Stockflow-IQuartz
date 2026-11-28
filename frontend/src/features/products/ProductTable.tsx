import type { Product } from "../../api/types";
import { Badge } from "../../components/Badge";
import { ErrorBanner } from "../../components/ErrorBanner";
import {
  formatExactTimestamp,
  formatIDR,
  formatRelativeTime,
} from "../../utils/format";

interface ProductTableProps {
  products: Product[];
  loading: boolean;
  error: string | null;
  page: number;
  limit: number;
  total: number;
  hasActiveFilters: boolean;
  onRetry: () => void;
  onClearFilters: () => void;
  onPageChange: (nextPage: number) => void;
  onAdjustStock: (product: Product) => void;
  onViewMovements: (product: Product) => void;
  onEdit: (product: Product) => void;
  onDelete: (product: Product) => void;
}

export function ProductTable({
  products,
  loading,
  error,
  page,
  limit,
  total,
  hasActiveFilters,
  onRetry,
  onClearFilters,
  onPageChange,
  onAdjustStock,
  onViewMovements,
  onEdit,
  onDelete,
}: ProductTableProps) {
  const totalPages = Math.max(1, Math.ceil(total / limit));
  const rangeStart = total === 0 ? 0 : (page - 1) * limit + 1;
  const rangeEnd = Math.min(total, page * limit);

  if (error) {
    return (
      <div className="panel-body">
        <ErrorBanner
          message="Failed to load products"
          detail={error}
          onRetry={onRetry}
        />
      </div>
    );
  }

  if (loading && products.length === 0) {
    return (
      <div className="empty-state" role="status" aria-live="polite">
        <p className="empty-state__title">Loading products...</p>
        <p className="empty-state__text">Fetching inventory records from the server.</p>
      </div>
    );
  }

  if (!loading && products.length === 0) {
    return (
      <div className="empty-state">
        <p className="empty-state__title">
          {hasActiveFilters ? "No matching products" : "No products yet"}
        </p>
        <p className="empty-state__text">
          {hasActiveFilters
            ? "Try adjusting your search query or status filter."
            : "Add your first SKU to start tracking stock and orders."}
        </p>
        {hasActiveFilters && (
          <button type="button" className="btn btn--secondary btn--sm" onClick={onClearFilters}>
            Reset filters
          </button>
        )}
      </div>
    );
  }

  return (
    <>
      <div className={`table-wrap ${loading ? "table-wrap--refreshing" : ""}`}>
        <table className="data-table">
          <thead>
            <tr>
              <th>SKU</th>
              <th>Name</th>
              <th className="col-right">Price</th>
              <th className="col-right">Stock</th>
              <th>Status</th>
              <th>Last movement</th>
              <th className="col-right">Actions</th>
            </tr>
          </thead>
          <tbody>
            {products.map((product) => {
              const isOut = product.stock === 0;
              const isLow = product.stock > 0 && product.stock <= 10;
              return (
                <tr key={product.id}>
                  <td className="cell-sku">
                    <span className="mono">{product.sku}</span>
                  </td>
                  <td className="cell-name">{product.name}</td>
                  <td className="col-right tabular-nums">{formatIDR(product.price)}</td>
                  <td className="col-right">
                    <div className="stock-cell">
                      <span className="stock-qty tabular-nums">{product.stock}</span>
                      {isOut && <Badge tone="danger">Out</Badge>}
                      {isLow && <Badge tone="warning">Low</Badge>}
                    </div>
                  </td>
                  <td>
                    <Badge tone={product.is_active ? "success" : "neutral"}>
                      {product.is_active ? "Active" : "Inactive"}
                    </Badge>
                  </td>
                  <td>
                    <button
                      type="button"
                      className="link-button"
                      title={formatExactTimestamp(product.last_movement_at)}
                      onClick={() => onViewMovements(product)}
                    >
                      {formatRelativeTime(product.last_movement_at)}
                    </button>
                  </td>
                  <td className="col-right">
                    <div className="row-actions">
                      <button
                        type="button"
                        className="btn btn--secondary btn--xs"
                        onClick={() => onAdjustStock(product)}
                      >
                        Adjust stock
                      </button>
                      <button
                        type="button"
                        className="btn btn--ghost btn--xs"
                        onClick={() => onViewMovements(product)}
                      >
                        History
                      </button>
                      <button
                        type="button"
                        className="btn btn--ghost btn--xs"
                        onClick={() => onEdit(product)}
                      >
                        Edit
                      </button>
                      <button
                        type="button"
                        className="btn btn--ghost-danger btn--xs"
                        onClick={() => onDelete(product)}
                      >
                        Delete
                      </button>
                    </div>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      <div className="table-footer">
        <div className="table-footer__meta tabular-nums">
          Showing {rangeStart}–{rangeEnd} of {total} product{total === 1 ? "" : "s"}
        </div>
        <div className="pagination">
          <button
            type="button"
            className="btn btn--secondary btn--sm"
            disabled={page <= 1 || loading}
            onClick={() => onPageChange(page - 1)}
          >
            Previous
          </button>
          <span className="pagination__page tabular-nums">
            Page {page} of {totalPages}
          </span>
          <button
            type="button"
            className="btn btn--secondary btn--sm"
            disabled={page >= totalPages || loading}
            onClick={() => onPageChange(page + 1)}
          >
            Next
          </button>
        </div>
      </div>
    </>
  );
}
