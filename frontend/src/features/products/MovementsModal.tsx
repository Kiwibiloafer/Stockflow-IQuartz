import { useCallback, useEffect, useState } from "react";
import { api } from "../../api/client";
import { getErrorMessage } from "../../api/errors";
import type { Product, StockMovement } from "../../api/types";
import { Badge } from "../../components/Badge";
import { ErrorBanner } from "../../components/ErrorBanner";
import { Modal } from "../../components/Modal";
import {
  formatExactTimestamp,
  formatRelativeTime,
  formatShortTimestamp,
} from "../../utils/format";

interface MovementsModalProps {
  product: Product;
  refreshKey: number;
  onClose: () => void;
  onOpenAdjust: (product: Product) => void;
}

export function MovementsModal({
  product,
  refreshKey,
  onClose,
  onOpenAdjust,
}: MovementsModalProps) {
  const [movements, setMovements] = useState<StockMovement[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadMovements = useCallback(
    async (signal?: AbortSignal) => {
      setLoading(true);
      setError(null);
      try {
        const res = await api.listMovements(product.id, signal);
        setMovements(res.data);
      } catch (err: unknown) {
        if (signal?.aborted) return;
        setError(getErrorMessage(err, "Failed to load movement history."));
      } finally {
        if (!signal?.aborted) {
          setLoading(false);
        }
      }
    },
    [product.id]
  );

  useEffect(() => {
    const controller = new AbortController();
    void loadMovements(controller.signal);
    return () => controller.abort();
  }, [loadMovements, refreshKey]);

  return (
    <Modal
      title="Stock Movement History"
      subtitle={`${product.sku} — ${product.name}`}
      size="lg"
      onClose={onClose}
    >
      <div className="info-strip info-strip--actions">
        <div>
          <span className="info-strip__label">Current Stock</span>
          <div className="info-strip__value tabular-nums">{product.stock} units</div>
        </div>
        <button
          type="button"
          className="btn btn--secondary btn--sm"
          onClick={() => onOpenAdjust(product)}
        >
          Adjust stock
        </button>
      </div>

      {error && (
        <ErrorBanner
          message="Could not load stock movements"
          detail={error}
          onRetry={() => void loadMovements()}
        />
      )}

      {!error && loading && (
        <div className="empty-state" role="status">
          <p className="empty-state__title">Loading movements...</p>
        </div>
      )}

      {!error && !loading && movements.length === 0 && (
        <div className="empty-state">
          <p className="empty-state__title">No stock movements recorded</p>
          <p className="empty-state__text">
            Adjustments, sales deductions, and cancellation restorations will appear here.
          </p>
        </div>
      )}

      {!error && !loading && movements.length > 0 && (
        <div className="table-wrap">
          <table className="data-table">
            <thead>
              <tr>
                <th>Type</th>
                <th className="col-right">Qty</th>
                <th>Note</th>
                <th>Recorded at</th>
              </tr>
            </thead>
            <tbody>
              {movements.map((m) => (
                <tr key={m.id}>
                  <td>
                    <Badge tone={m.type === "in" ? "success" : "danger"}>
                      {m.type === "in" ? "IN" : "OUT"}
                    </Badge>
                  </td>
                  <td className="col-right tabular-nums">
                    <span className={m.type === "in" ? "qty-in" : "qty-out"}>
                      {m.type === "in" ? `+${m.qty}` : `-${m.qty}`}
                    </span>
                  </td>
                  <td>{m.note || "—"}</td>
                  <td title={formatExactTimestamp(m.created_at)}>
                    <div className="timestamp-cell">
                      <span>{formatRelativeTime(m.created_at)}</span>
                      <span className="timestamp-cell__exact">
                        {formatShortTimestamp(m.created_at)}
                      </span>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Modal>
  );
}
