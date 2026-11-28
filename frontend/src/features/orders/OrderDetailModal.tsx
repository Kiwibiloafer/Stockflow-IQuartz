import { useCallback, useEffect, useState } from "react";
import { api } from "../../api/client";
import { getErrorMessage, isApiError } from "../../api/errors";
import type { Order } from "../../api/types";
import { Badge } from "../../components/Badge";
import { ErrorBanner } from "../../components/ErrorBanner";
import { Modal } from "../../components/Modal";
import { formatExactTimestamp, formatIDR, formatShortTimestamp } from "../../utils/format";

interface OrderDetailModalProps {
  orderId: number;
  initialOrder?: Order;
  onClose: () => void;
  onOrderCancelled: (order: Order) => void;
}

export function OrderDetailModal({
  orderId,
  initialOrder,
  onClose,
  onOrderCancelled,
}: OrderDetailModalProps) {
  const [order, setOrder] = useState<Order | null>(initialOrder ?? null);
  const [loading, setLoading] = useState(!initialOrder);
  const [error, setError] = useState<string | null>(null);
  const [confirmingCancel, setConfirmingCancel] = useState(false);
  const [cancelling, setCancelling] = useState(false);
  const [cancelError, setCancelError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const fetchOrder = useCallback(
    async (signal?: AbortSignal) => {
      setLoading(true);
      setError(null);
      try {
        const fresh = await api.getOrder(orderId, signal);
        setOrder(fresh);
      } catch (err: unknown) {
        if (signal?.aborted) return;
        setError(getErrorMessage(err, `Failed to load order #${orderId}.`));
      } finally {
        if (!signal?.aborted) {
          setLoading(false);
        }
      }
    },
    [orderId]
  );

  useEffect(() => {
    if (initialOrder && initialOrder.id === orderId) {
      setOrder(initialOrder);
      setLoading(false);
      return;
    }
    const controller = new AbortController();
    void fetchOrder(controller.signal);
    return () => controller.abort();
  }, [orderId, initialOrder, fetchOrder]);

  const handleConfirmCancel = async () => {
    if (!order) return;
    setCancelling(true);
    setCancelError(null);
    setNotice(null);

    try {
      const updated = await api.cancelOrder(order.id);
      setOrder(updated);
      setConfirmingCancel(false);
      setNotice("Order cancelled and stock restored to inventory.");
      onOrderCancelled(updated);
    } catch (err: unknown) {
      setConfirmingCancel(false);
      if (isApiError(err) && err.status === 409) {
        setCancelError(err.message);
        // Sync latest state from backend when another request already cancelled this order.
        void fetchOrder();
        onOrderCancelled(order);
      } else {
        setCancelError(getErrorMessage(err, "Failed to cancel order."));
      }
    } finally {
      setCancelling(false);
    }
  };

  return (
    <Modal
      title={`Sales Order #${orderId}`}
      subtitle={order ? `Customer: ${order.customer_name}` : undefined}
      size="lg"
      onClose={onClose}
      disableClose={cancelling}
    >
      {error && !order && (
        <ErrorBanner
          message={`Could not load order #${orderId}`}
          detail={error}
          onRetry={() => void fetchOrder()}
        />
      )}

      {loading && !order && (
        <div className="empty-state" role="status">
          <p className="empty-state__title">Loading order details...</p>
        </div>
      )}

      {order && (
        <div className="form-stack">
          {notice && (
            <div className="alert alert--success" role="status">
              <div className="alert__content">
                <div className="alert__title">{notice}</div>
              </div>
            </div>
          )}

          {cancelError && <ErrorBanner message={cancelError} />}

          <div className="order-meta-grid">
            <div className="meta-item">
              <span className="meta-item__label">Status</span>
              <div>
                <Badge tone={order.status === "CREATED" ? "info" : "neutral"}>
                  {order.status}
                </Badge>
              </div>
            </div>

            <div className="meta-item">
              <span className="meta-item__label">Customer</span>
              <span className="meta-item__value">{order.customer_name}</span>
            </div>

            <div className="meta-item" title={formatExactTimestamp(order.created_at)}>
              <span className="meta-item__label">Created</span>
              <span className="meta-item__value">{formatShortTimestamp(order.created_at)}</span>
            </div>

            <div className="meta-item">
              <span className="meta-item__label">
                {order.cancelled_at ? "Cancelled" : "Server Total"}
              </span>
              <span className="meta-item__value tabular-nums">
                {order.cancelled_at
                  ? formatShortTimestamp(order.cancelled_at)
                  : formatIDR(order.total)}
              </span>
            </div>
          </div>

          <div className="table-wrap">
            <table className="data-table">
              <thead>
                <tr>
                  <th>SKU</th>
                  <th>Product</th>
                  <th className="col-right">Qty</th>
                  <th className="col-right">Unit Price</th>
                  <th className="col-right">Subtotal</th>
                </tr>
              </thead>
              <tbody>
                {order.items.map((item) => (
                  <tr key={item.id}>
                    <td className="mono">{item.sku}</td>
                    <td>{item.product_name}</td>
                    <td className="col-right tabular-nums">{item.qty}</td>
                    <td className="col-right tabular-nums">{formatIDR(item.unit_price)}</td>
                    <td className="col-right tabular-nums">{formatIDR(item.subtotal)}</td>
                  </tr>
                ))}
              </tbody>
              <tfoot>
                <tr className="order-total-row">
                  <td colSpan={4} className="col-right">
                    Server-Computed Total
                  </td>
                  <td className="col-right tabular-nums">{formatIDR(order.total)}</td>
                </tr>
              </tfoot>
            </table>
          </div>

          {confirmingCancel && order.status === "CREATED" && (
            <div className="confirm-bar" role="alertdialog" aria-label="Confirm order cancellation">
              <div>
                <strong>Cancel Order #{order.id}?</strong>
                <p className="confirm-bar__text">
                  This marks the order as CANCELLED and restores all item quantities to stock once.
                </p>
              </div>
              <div className="confirm-bar__actions">
                <button
                  type="button"
                  className="btn btn--secondary btn--sm"
                  onClick={() => setConfirmingCancel(false)}
                  disabled={cancelling}
                >
                  Keep Order
                </button>
                <button
                  type="button"
                  className="btn btn--danger btn--sm"
                  onClick={() => void handleConfirmCancel()}
                  disabled={cancelling}
                >
                  {cancelling ? "Cancelling..." : "Confirm Cancel"}
                </button>
              </div>
            </div>
          )}

          <div className="modal__footer">
            {order.status === "CREATED" && !confirmingCancel ? (
              <button
                type="button"
                className="btn btn--danger"
                onClick={() => {
                  setCancelError(null);
                  setConfirmingCancel(true);
                }}
              >
                Cancel Order
              </button>
            ) : (
              <span />
            )}

            <button
              type="button"
              className="btn btn--secondary"
              onClick={onClose}
              disabled={cancelling}
            >
              Done
            </button>
          </div>
        </div>
      )}
    </Modal>
  );
}
