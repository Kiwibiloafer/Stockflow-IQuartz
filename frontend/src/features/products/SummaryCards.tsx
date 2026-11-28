import type { InventorySummary, ProductStatusFilter } from "../../api/types";
import { ErrorBanner } from "../../components/ErrorBanner";
import { formatIDR } from "../../utils/format";

interface SummaryCardsProps {
  summary: InventorySummary | null;
  loading: boolean;
  error: string | null;
  activeFilter: ProductStatusFilter;
  onRetry: () => void;
  onSelectFilter: (filter: ProductStatusFilter) => void;
}

export function SummaryCards({
  summary,
  loading,
  error,
  activeFilter,
  onRetry,
  onSelectFilter,
}: SummaryCardsProps) {
  if (error && !summary) {
    return (
      <section aria-label="Inventory summary" className="section-block">
        <ErrorBanner
          message="Could not load inventory summary"
          detail={error}
          onRetry={onRetry}
        />
      </section>
    );
  }

  if (loading && !summary) {
    return (
      <section aria-label="Inventory summary" className="summary-grid section-block">
        {Array.from({ length: 4 }).map((_, idx) => (
          <div key={idx} className="summary-card summary-card--loading">
            <div className="skeleton skeleton--label" />
            <div className="skeleton skeleton--value" />
          </div>
        ))}
      </section>
    );
  }

  if (!summary) {
    return null;
  }

  return (
    <section aria-label="Inventory summary" className="section-block">
      {error && (
        <div className="stack-gap-sm">
          <ErrorBanner
            message="Summary refresh failed"
            detail={error}
            onRetry={onRetry}
          />
        </div>
      )}
      <div className="summary-grid">
        <button
          type="button"
          className={`summary-card summary-card--interactive ${
            activeFilter === "all" ? "summary-card--selected" : ""
          }`}
          onClick={() => onSelectFilter("all")}
        >
          <span className="summary-card__label">Total Products</span>
          <span className="summary-card__value tabular-nums">{summary.total_products}</span>
          <span className="summary-card__hint">All catalog SKUs</span>
        </button>

        <button
          type="button"
          className={`summary-card summary-card--interactive ${
            activeFilter === "active" ? "summary-card--selected" : ""
          }`}
          onClick={() => onSelectFilter("active")}
        >
          <span className="summary-card__label">Active Products</span>
          <span className="summary-card__value tabular-nums">{summary.active_products}</span>
          <span className="summary-card__hint">Available for sales</span>
        </button>

        <div className="summary-card">
          <span className="summary-card__label">Total Stock Value</span>
          <span className="summary-card__value tabular-nums">
            {formatIDR(summary.total_stock_value)}
          </span>
          <span className="summary-card__hint">Server-calculated inventory value</span>
        </div>

        <button
          type="button"
          className={`summary-card summary-card--interactive ${
            summary.low_stock_products > 0 ? "summary-card--warning" : ""
          } ${activeFilter === "low_stock" ? "summary-card--selected" : ""}`}
          onClick={() => onSelectFilter("low_stock")}
        >
          <span className="summary-card__label">Low Stock (&le; 10)</span>
          <span className="summary-card__value tabular-nums">{summary.low_stock_products}</span>
          <span className="summary-card__hint">Requires replenishment review</span>
        </button>
      </div>
    </section>
  );
}
