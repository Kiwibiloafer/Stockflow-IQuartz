import { useEffect, useState, type FormEvent } from "react";
import { api } from "../../api/client";
import { getErrorMessage, isApiError } from "../../api/errors";
import type { Order, Product } from "../../api/types";
import { ErrorBanner } from "../../components/ErrorBanner";
import { Modal } from "../../components/Modal";
import { formatIDR, parsePositiveInt } from "../../utils/format";

interface DraftOrderLine {
  rowId: number;
  sku: string;
  qtyInput: string;
}

interface StockConflict {
  sku: string;
  available?: number;
  message: string;
}

interface CreateOrderModalProps {
  onClose: () => void;
  onCreated: (order: Order) => void;
}

let nextRowId = 1;

function createEmptyLine(sku = ""): DraftOrderLine {
  return { rowId: nextRowId++, sku, qtyInput: "1" };
}

export function CreateOrderModal({ onClose, onCreated }: CreateOrderModalProps) {
  const [catalog, setCatalog] = useState<Product[]>([]);
  const [catalogLoading, setCatalogLoading] = useState(true);
  const [catalogError, setCatalogError] = useState<string | null>(null);

  const [customerName, setCustomerName] = useState("");
  const [lines, setLines] = useState<DraftOrderLine[]>([createEmptyLine()]);
  const [submitting, setSubmitting] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);
  const [stockConflict, setStockConflict] = useState<StockConflict | null>(null);

  const loadCatalog = async (signal?: AbortSignal) => {
    setCatalogLoading(true);
    setCatalogError(null);
    try {
      const res = await api.listProducts({ status: "active", page: 1, limit: 100 }, signal);
      setCatalog(res.data);
    } catch (err: unknown) {
      if (signal?.aborted) return;
      setCatalogError(getErrorMessage(err, "Failed to load active products."));
    } finally {
      if (!signal?.aborted) {
        setCatalogLoading(false);
      }
    }
  };

  useEffect(() => {
    const controller = new AbortController();
    void loadCatalog(controller.signal);
    return () => controller.abort();
  }, []);

  const selectedSkus = new Set(lines.map((l) => l.sku).filter((s) => s !== ""));

  const updateLine = (rowId: number, patch: Partial<DraftOrderLine>) => {
    setLines((prev) => prev.map((line) => (line.rowId === rowId ? { ...line, ...patch } : line)));
    setFormError(null);
    setStockConflict(null);
  };

  const addLine = () => {
    setLines((prev) => [...prev, createEmptyLine()]);
  };

  const removeLine = (rowId: number) => {
    setLines((prev) => (prev.length > 1 ? prev.filter((line) => line.rowId !== rowId) : prev));
    setFormError(null);
    setStockConflict(null);
  };

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setFormError(null);
    setStockConflict(null);

    const trimmedCustomer = customerName.trim();
    if (!trimmedCustomer) {
      setFormError("Customer name is required.");
      return;
    }

    const itemsPayload: Array<{ sku: string; qty: number }> = [];
    const seen = new Set<string>();

    for (let i = 0; i < lines.length; i += 1) {
      const line = lines[i];
      const sku = line.sku.trim();
      if (!sku) {
        setFormError(`Row ${i + 1}: please select a product SKU.`);
        return;
      }
      if (seen.has(sku)) {
        setFormError(`Duplicate SKU ${sku}: combine quantities into one row.`);
        return;
      }
      const qty = parsePositiveInt(line.qtyInput);
      if (qty === null) {
        setFormError(`Row ${i + 1} (${sku}): quantity must be a positive whole number.`);
        return;
      }
      seen.add(sku);
      itemsPayload.push({ sku, qty });
    }

    setSubmitting(true);
    try {
      const order = await api.createOrder({
        customer_name: trimmedCustomer,
        items: itemsPayload,
      });
      onCreated(order);
    } catch (err: unknown) {
      if (isApiError(err) && err.code === "INSUFFICIENT_STOCK" && err.sku) {
        setStockConflict({
          sku: err.sku,
          available: err.available,
          message: err.message,
        });
        setFormError(
          err.available !== undefined
            ? `Insufficient stock for ${err.sku}. Available: ${err.available} unit${err.available === 1 ? "" : "s"}. No stock was deducted.`
            : err.message
        );
        // Refresh catalog stock counts so the user sees updated server stock immediately.
        void loadCatalog();
      } else {
        setFormError(getErrorMessage(err, "Could not create order."));
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Modal
      title="Create Sales Order"
      subtitle="All items are validated and deducted atomically in a single transaction."
      size="lg"
      onClose={onClose}
      disableClose={submitting}
    >
      <form onSubmit={handleSubmit} className="form-stack" noValidate>
        {catalogError && (
          <ErrorBanner
            message="Could not load active product list"
            detail={catalogError}
            onRetry={() => void loadCatalog()}
          />
        )}

        {formError && <ErrorBanner message={formError} />}

        <div className="field">
          <label htmlFor="order-customer" className="field__label">
            Customer name
          </label>
          <input
            id="order-customer"
            type="text"
            className="input"
            value={customerName}
            onChange={(e) => {
              setCustomerName(e.target.value);
              setFormError(null);
            }}
            disabled={submitting}
            placeholder="e.g. PT Sinar Jaya"
            autoFocus
            required
          />
        </div>

        <div className="field">
          <div className="field__label-row">
            <span className="field__label">Order items</span>
            <button
              type="button"
              className="btn btn--secondary btn--xs"
              onClick={addLine}
              disabled={submitting || catalogLoading}
            >
              + Add item
            </button>
          </div>

          <div className="order-lines">
            {lines.map((line, index) => {
              const isConflict = stockConflict !== null && stockConflict.sku === line.sku;
              const selectedProduct = catalog.find((p) => p.sku === line.sku);

              return (
                <div
                  key={line.rowId}
                  className={`order-line ${isConflict ? "order-line--conflict" : ""}`}
                >
                  <div className="order-line__grid">
                    <div className="field">
                      <label htmlFor={`sku-${line.rowId}`} className="sr-only">
                        Item {index + 1} SKU
                      </label>
                      <select
                        id={`sku-${line.rowId}`}
                        className="input"
                        value={line.sku}
                        onChange={(e) => updateLine(line.rowId, { sku: e.target.value })}
                        disabled={submitting || catalogLoading}
                      >
                        <option value="">
                          {catalogLoading ? "Loading active SKUs..." : "Select active product SKU..."}
                        </option>
                        {catalog.map((p) => {
                          const takenElsewhere = selectedSkus.has(p.sku) && p.sku !== line.sku;
                          return (
                            <option key={p.id} value={p.sku} disabled={takenElsewhere}>
                              {p.sku} — {p.name} ({formatIDR(p.price)} · Stock: {p.stock})
                              {takenElsewhere ? " [already added]" : ""}
                            </option>
                          );
                        })}
                      </select>
                    </div>

                    <div className="field order-line__qty">
                      <label htmlFor={`qty-${line.rowId}`} className="sr-only">
                        Item {index + 1} quantity
                      </label>
                      <input
                        id={`qty-${line.rowId}`}
                        type="text"
                        inputMode="numeric"
                        className="input tabular-nums"
                        value={line.qtyInput}
                        onChange={(e) => updateLine(line.rowId, { qtyInput: e.target.value })}
                        disabled={submitting}
                        placeholder="Qty"
                        aria-label={`Quantity for item ${index + 1}`}
                      />
                    </div>

                    <button
                      type="button"
                      className="btn btn--ghost-danger btn--sm"
                      onClick={() => removeLine(line.rowId)}
                      disabled={submitting || lines.length === 1}
                      aria-label={`Remove item ${index + 1}`}
                    >
                      Remove
                    </button>
                  </div>

                  {isConflict && (
                    <div className="order-line__conflict-note" role="alert">
                      Insufficient stock for <strong className="mono">{stockConflict.sku}</strong>
                      {stockConflict.available !== undefined
                        ? ` — available on server: ${stockConflict.available} unit${
                            stockConflict.available === 1 ? "" : "s"
                          }.`
                        : "."}
                    </div>
                  )}

                  {!isConflict && selectedProduct && (
                    <div className="order-line__meta">
                      Current stock: <strong className="tabular-nums">{selectedProduct.stock}</strong> ·
                      Catalog price: <span className="tabular-nums">{formatIDR(selectedProduct.price)}</span>
                    </div>
                  )}
                </div>
              );
            })}
          </div>
          <p className="field__hint">
            Authoritative unit prices and order total are calculated by the server upon submission.
          </p>
        </div>

        <div className="modal__footer">
          <button
            type="button"
            className="btn btn--secondary"
            onClick={onClose}
            disabled={submitting}
          >
            Cancel
          </button>
          <button
            type="submit"
            className="btn btn--primary"
            disabled={submitting || catalogLoading}
          >
            {submitting ? "Creating Order..." : "Create Order"}
          </button>
        </div>
      </form>
    </Modal>
  );
}
