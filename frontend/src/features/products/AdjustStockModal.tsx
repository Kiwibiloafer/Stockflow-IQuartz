import { useState, type FormEvent } from "react";
import { api } from "../../api/client";
import { getErrorMessage, isApiError } from "../../api/errors";
import type { AdjustStockResponse, MovementType, Product } from "../../api/types";
import { ErrorBanner } from "../../components/ErrorBanner";
import { Modal } from "../../components/Modal";
import { parsePositiveInt } from "../../utils/format";

interface AdjustStockModalProps {
  product: Product;
  onClose: () => void;
  onAdjusted: (result: AdjustStockResponse) => void;
}

export function AdjustStockModal({
  product,
  onClose,
  onAdjusted,
}: AdjustStockModalProps) {
  const [type, setType] = useState<MovementType>("in");
  const [qtyInput, setQtyInput] = useState("1");
  const [note, setNote] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [availableHint, setAvailableHint] = useState<number | null>(null);

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError(null);
    setAvailableHint(null);

    const qty = parsePositiveInt(qtyInput);
    if (qty === null) {
      setError("Quantity must be a positive whole number.");
      return;
    }

    setSubmitting(true);
    try {
      const result = await api.adjustStock(product.id, {
        type,
        qty,
        note: note.trim(),
      });
      onAdjusted(result);
    } catch (err: unknown) {
      if (isApiError(err) && err.code === "INSUFFICIENT_STOCK") {
        setError(err.message);
        if (err.available !== undefined) {
          setAvailableHint(err.available);
        }
      } else {
        setError(getErrorMessage(err, "Could not adjust stock."));
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Modal
      title="Adjust Stock"
      subtitle={`${product.sku} — ${product.name}`}
      size="sm"
      onClose={onClose}
      disableClose={submitting}
    >
      <div className="info-strip">
        <div>
          <span className="info-strip__label">Current Stock</span>
          <div className="info-strip__value tabular-nums">{product.stock} units</div>
        </div>
        <div>
          <span className="info-strip__label">SKU</span>
          <div className="info-strip__value mono">{product.sku}</div>
        </div>
      </div>

      <form onSubmit={handleSubmit} className="form-stack" noValidate>
        {error && (
          <ErrorBanner
            message={error}
            detail={
              availableHint !== null
                ? `Current available stock on server: ${availableHint} unit${availableHint === 1 ? "" : "s"}.`
                : undefined
            }
          />
        )}

        <div className="field">
          <span className="field__label">Direction</span>
          <div className="segmented" role="radiogroup" aria-label="Stock direction">
            <button
              type="button"
              role="radio"
              aria-checked={type === "in"}
              className={`segmented__btn ${type === "in" ? "segmented__btn--active" : ""}`}
              onClick={() => {
                setType("in");
                setError(null);
                setAvailableHint(null);
              }}
              disabled={submitting}
            >
              Stock In (+)
            </button>
            <button
              type="button"
              role="radio"
              aria-checked={type === "out"}
              className={`segmented__btn ${type === "out" ? "segmented__btn--active" : ""}`}
              onClick={() => {
                setType("out");
                setError(null);
                setAvailableHint(null);
              }}
              disabled={submitting}
            >
              Stock Out (-)
            </button>
          </div>
        </div>

        <div className="field">
          <label htmlFor="adjust-qty" className="field__label">
            Quantity
          </label>
          <input
            id="adjust-qty"
            type="text"
            inputMode="numeric"
            className="input tabular-nums"
            value={qtyInput}
            onChange={(e) => setQtyInput(e.target.value)}
            disabled={submitting}
            autoFocus
            required
          />
        </div>

        <div className="field">
          <label htmlFor="adjust-note" className="field__label">
            Note <span className="field__optional">(optional)</span>
          </label>
          <input
            id="adjust-note"
            type="text"
            className="input"
            value={note}
            onChange={(e) => setNote(e.target.value)}
            disabled={submitting}
            placeholder={
              type === "in"
                ? "e.g. Supplier delivery PO-2026-042"
                : "e.g. Damaged unit write-off"
            }
          />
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
          <button type="submit" className="btn btn--primary" disabled={submitting}>
            {submitting
              ? "Applying..."
              : type === "in"
              ? "Record Stock In"
              : "Record Stock Out"}
          </button>
        </div>
      </form>
    </Modal>
  );
}
