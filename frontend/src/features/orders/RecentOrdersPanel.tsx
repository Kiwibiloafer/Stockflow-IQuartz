import { useState, type FormEvent } from "react";
import type { OrderSummary } from "../../api/types";
import { Badge } from "../../components/Badge";
import { ErrorBanner } from "../../components/ErrorBanner";
import {
  formatExactTimestamp,
  formatIDR,
  formatRelativeTime,
  parsePositiveInt,
} from "../../utils/format";

interface RecentOrdersPanelProps {
  orders: OrderSummary[];
  loading: boolean;
  error: string | null;
  onRetry: () => void;
  onOpenOrder: (orderId: number) => void;
  onCreateOrder: () => void;
}

export function RecentOrdersPanel({
  orders,
  loading,
  error,
  onRetry,
  onOpenOrder,
  onCreateOrder,
}: RecentOrdersPanelProps) {
  const [lookupInput, setLookupInput] = useState("");
  const [lookupError, setLookupError] = useState<string | null>(null);

  const handleLookup = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const id = parsePositiveInt(lookupInput);
    if (id === null) {
      setLookupError("Enter a valid positive order ID.");
      return;
    }
    setLookupError(null);
    onOpenOrder(id);
  };

  return (
    <div className="panel">
      <div className="panel-toolbar">
        <div>
          <h2 className="panel-title">Recent Sales Orders</h2>
          <p className="panel-subtitle">Inspect order items, server-computed totals, or cancel active orders.</p>
        </div>
        <form className="lookup-form" onSubmit={handleLookup} noValidate>
          <label htmlFor="order-lookup-id" className="sr-only">
            Look up order by ID
          </label>
          <input
            id="order-lookup-id"
            type="text"
            inputMode="numeric"
            className="input input--compact tabular-nums"
            placeholder="Order ID..."
            value={lookupInput}
            onChange={(e) => {
              setLookupInput(e.target.value);
              setLookupError(null);
            }}
          />
          <button type="submit" className="btn btn--secondary btn--sm">
            Open Order
          </button>
        </form>
      </div>

      {lookupError && (
        <div className="panel-body panel-body--tight">
          <ErrorBanner message={lookupError} onDismiss={() => setLookupError(null)} />
        </div>
      )}

      {error && (
        <div className="panel-body">
          <ErrorBanner message="Failed to load recent orders" detail={error} onRetry={onRetry} />
        </div>
      )}

      {!error && loading && orders.length === 0 && (
        <div className="empty-state" role="status">
          <p className="empty-state__title">Loading recent orders...</p>
        </div>
      )}

      {!error && !loading && orders.length === 0 && (
        <div className="empty-state">
          <p className="empty-state__title">No sales orders yet</p>
          <p className="empty-state__text">
            Create an order to deduct inventory atomically and inspect the server-calculated total.
          </p>
          <button type="button" className="btn btn--primary btn--sm" onClick={onCreateOrder}>
            Create First Order
          </button>
        </div>
      )}

      {!error && orders.length > 0 && (
        <div className={`table-wrap ${loading ? "table-wrap--refreshing" : ""}`}>
          <table className="data-table">
            <thead>
              <tr>
                <th>Order</th>
                <th>Customer</th>
                <th className="col-right">Items</th>
                <th className="col-right">Total</th>
                <th>Status</th>
                <th>Created</th>
                <th className="col-right">Actions</th>
              </tr>
            </thead>
            <tbody>
              {orders.map((o) => (
                <tr key={o.id}>
                  <td className="mono">#{o.id}</td>
                  <td className="cell-name">{o.customer_name}</td>
                  <td className="col-right tabular-nums">{o.item_count}</td>
                  <td className="col-right tabular-nums">{formatIDR(o.total)}</td>
                  <td>
                    <Badge tone={o.status === "CREATED" ? "info" : "neutral"}>{o.status}</Badge>
                  </td>
                  <td title={formatExactTimestamp(o.created_at)}>
                    {formatRelativeTime(o.created_at)}
                  </td>
                  <td className="col-right">
                    <button
                      type="button"
                      className="btn btn--secondary btn--xs"
                      onClick={() => onOpenOrder(o.id)}
                    >
                      View details
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
