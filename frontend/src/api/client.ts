import { ApiError } from "./errors";
import type {
  AdjustStockRequest,
  AdjustStockResponse,
  ApiErrorEnvelope,
  CreateOrderRequest,
  CreateProductRequest,
  InventorySummary,
  MovementListResponse,
  Order,
  OrderListResponse,
  Product,
  ProductListParams,
  ProductListResponse,
  UpdateProductRequest,
} from "./types";

const API_BASE = "/api";

function isApiErrorEnvelope(value: unknown): value is ApiErrorEnvelope {
  if (typeof value !== "object" || value === null || !("error" in value)) {
    return false;
  }
  const inner = (value as { error: unknown }).error;
  return (
    typeof inner === "object" &&
    inner !== null &&
    "code" in inner &&
    typeof (inner as { code: unknown }).code === "string" &&
    "message" in inner &&
    typeof (inner as { message: unknown }).message === "string"
  );
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response;
  try {
    response = await fetch(`${API_BASE}${path}`, {
      ...init,
      headers: {
        ...(init?.body ? { "Content-Type": "application/json" } : {}),
        ...(init?.headers ?? {}),
      },
    });
  } catch {
    throw new ApiError(0, {
      code: "NETWORK_ERROR",
      message: "Unable to reach the StockFlow API. Verify the Go server is running.",
    });
  }

  if (response.status === 204) {
    return undefined as T;
  }

  const contentType = response.headers.get("content-type") ?? "";
  let parsed: unknown = null;
  if (contentType.includes("application/json")) {
    try {
      parsed = await response.json();
    } catch {
      parsed = null;
    }
  }

  if (!response.ok) {
    if (isApiErrorEnvelope(parsed)) {
      throw new ApiError(response.status, parsed.error);
    }
    throw new ApiError(response.status, {
      code: "HTTP_ERROR",
      message: `Request failed with status ${response.status}`,
    });
  }

  return parsed as T;
}

export const api = {
  getSummary(signal?: AbortSignal): Promise<InventorySummary> {
    return request<InventorySummary>("/summary", { signal });
  },

  listProducts(params: ProductListParams = {}, signal?: AbortSignal): Promise<ProductListResponse> {
    const query = new URLSearchParams();
    if (params.search && params.search.trim() !== "") {
      query.set("search", params.search.trim());
    }
    if (params.status && params.status !== "all") {
      query.set("status", params.status);
    }
    if (params.page !== undefined) {
      query.set("page", String(params.page));
    }
    if (params.limit !== undefined) {
      query.set("limit", String(params.limit));
    }
    const qs = query.toString();
    return request<ProductListResponse>(`/products${qs ? `?${qs}` : ""}`, { signal });
  },

  createProduct(body: CreateProductRequest): Promise<Product> {
    return request<Product>("/products", {
      method: "POST",
      body: JSON.stringify(body),
    });
  },

  updateProduct(id: number, body: UpdateProductRequest): Promise<Product> {
    return request<Product>(`/products/${id}`, {
      method: "PUT",
      body: JSON.stringify(body),
    });
  },

  deleteProduct(id: number): Promise<void> {
    return request<void>(`/products/${id}`, {
      method: "DELETE",
    });
  },

  adjustStock(productId: number, body: AdjustStockRequest): Promise<AdjustStockResponse> {
    return request<AdjustStockResponse>(`/products/${productId}/stock`, {
      method: "POST",
      body: JSON.stringify(body),
    });
  },

  listMovements(productId: number, signal?: AbortSignal): Promise<MovementListResponse> {
    return request<MovementListResponse>(`/products/${productId}/movements`, { signal });
  },

  createOrder(body: CreateOrderRequest): Promise<Order> {
    return request<Order>("/orders", {
      method: "POST",
      body: JSON.stringify(body),
    });
  },

  getOrder(id: number, signal?: AbortSignal): Promise<Order> {
    return request<Order>(`/orders/${id}`, { signal });
  },

  listRecentOrders(limit = 20, signal?: AbortSignal): Promise<OrderListResponse> {
    return request<OrderListResponse>(`/orders?limit=${limit}`, { signal });
  },

  cancelOrder(id: number): Promise<Order> {
    return request<Order>(`/orders/${id}/cancel`, {
      method: "POST",
    });
  },
};
