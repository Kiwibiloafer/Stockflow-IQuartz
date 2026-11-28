import { useState, type FormEvent } from "react";
import { api } from "../../api/client";
import { getErrorMessage } from "../../api/errors";
import type { Product } from "../../api/types";
import { ErrorBanner } from "../../components/ErrorBanner";
import { Modal } from "../../components/Modal";
import { parseNonNegativeInt } from "../../utils/format";

interface ProductFormModalProps {
  mode: "create" | "edit";
  product?: Product;
  onClose: () => void;
  onSaved: (product: Product, mode: "create" | "edit") => void;
}

export function ProductFormModal({
  mode,
  product,
  onClose,
  onSaved,
}: ProductFormModalProps) {
  const [sku, setSku] = useState(product?.sku ?? "");
  const [name, setName] = useState(product?.name ?? "");
  const [priceInput, setPriceInput] = useState(product ? String(product.price) : "");
  const [isActive, setIsActive] = useState(product?.is_active ?? true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError(null);

    const trimmedSku = sku.trim();
    const trimmedName = name.trim();
    const parsedPrice = parseNonNegativeInt(priceInput);

    if (mode === "create" && !trimmedSku) {
      setError("SKU is required.");
      return;
    }
    if (!trimmedName) {
      setError("Product name is required.");
      return;
    }
    if (parsedPrice === null) {
      setError("Price must be a non-negative whole number in IDR.");
      return;
    }

    setSubmitting(true);
    try {
      const saved =
        mode === "create"
          ? await api.createProduct({
              sku: trimmedSku,
              name: trimmedName,
              price: parsedPrice,
              is_active: isActive,
            })
          : await api.updateProduct(product!.id, {
              name: trimmedName,
              price: parsedPrice,
              is_active: isActive,
            });
      onSaved(saved, mode);
    } catch (err: unknown) {
      setError(getErrorMessage(err, "Could not save product."));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Modal
      title={mode === "create" ? "Add Product" : `Edit Product — ${product?.sku}`}
      subtitle={
        mode === "create"
          ? "New products start with 0 stock. Use Adjust Stock after creation to receive inventory."
          : "SKU is fixed after creation. Use Adjust Stock to change stock quantity."
      }
      onClose={onClose}
      disableClose={submitting}
    >
      <form onSubmit={handleSubmit} className="form-stack" noValidate>
        {error && <ErrorBanner message={error} />}

        <div className="field">
          <label htmlFor="product-sku" className="field__label">
            SKU
          </label>
          <input
            id="product-sku"
            type="text"
            className="input mono"
            value={sku}
            onChange={(e) => setSku(e.target.value)}
            disabled={mode === "edit" || submitting}
            placeholder="e.g. KB-MECH-02"
            autoFocus={mode === "create"}
            required
          />
        </div>

        <div className="field">
          <label htmlFor="product-name" className="field__label">
            Product name
          </label>
          <input
            id="product-name"
            type="text"
            className="input"
            value={name}
            onChange={(e) => setName(e.target.value)}
            disabled={submitting}
            placeholder="e.g. Mechanical Keyboard 75%"
            autoFocus={mode === "edit"}
            required
          />
        </div>

        <div className="field">
          <label htmlFor="product-price" className="field__label">
            Unit price (IDR)
          </label>
          <input
            id="product-price"
            type="text"
            inputMode="numeric"
            className="input tabular-nums"
            value={priceInput}
            onChange={(e) => setPriceInput(e.target.value)}
            disabled={submitting}
            placeholder="e.g. 850000"
            required
          />
          <span className="field__hint">Whole integer rupiah amount (no decimals).</span>
        </div>

        <label className="checkbox-row">
          <input
            type="checkbox"
            checked={isActive}
            onChange={(e) => setIsActive(e.target.checked)}
            disabled={submitting}
          />
          <span>Active (available for new sales orders)</span>
        </label>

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
              ? "Saving..."
              : mode === "create"
              ? "Create Product"
              : "Save Changes"}
          </button>
        </div>
      </form>
    </Modal>
  );
}
