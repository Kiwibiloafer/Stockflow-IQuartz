export type ProductStatusFilter = "all" | "active" | "inactive" | "low_stock";

export type MovementType = "in" | "out";

export type OrderStatus = "CREATED" | "CANCELLED";

export interface Product {
  id: number;
  sku: string;
  name: string;
  price: number;
  stock: number;
  is_active: boolean;
  last_movement_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface ProductListParams {
  search?: string;
  status?: ProductStatusFilter;
  page?: number;
  limit?: number;
}

export interface ProductListResponse {
  data: Product[];
  page: number;
  limit: number;
  total: number;
}

export interface CreateProductRequest {
  sku: string;
  name: string;
  price: number;
  is_active: boolean;
}

export interface UpdateProductRequest {
  name: string;
  price: number;
  is_active: boolean;
}

export interface StockMovement {
  id: number;
  product_id: number;
  type: MovementType;
  qty: number;
  note: string;
  created_at: string;
}

export interface MovementListResponse {
  data: StockMovement[];
}

export interface AdjustStockRequest {
  type: MovementType;
  qty: number;
  note: string;
}

export interface AdjustStockResponse {
  product: Product;
  movement: StockMovement;
}

export interface CreateOrderItemRequest {
  sku: string;
  qty: number;
}

export interface CreateOrderRequest {
  customer_name: string;
  items: CreateOrderItemRequest[];
}

export interface OrderItem {
  id: number;
  order_id: number;
  sku: string;
  product_name: string;
  qty: number;
  unit_price: number;
  subtotal: number;
}

export interface Order {
  id: number;
  customer_name: string;
  status: OrderStatus;
  total: number;
  items: OrderItem[];
  created_at: string;
  cancelled_at: string | null;
}

export interface OrderSummary {
  id: number;
  customer_name: string;
  status: OrderStatus;
  total: number;
  item_count: number;
  created_at: string;
  cancelled_at: string | null;
}

export interface OrderListResponse {
  data: OrderSummary[];
}

export interface InventorySummary {
  total_products: number;
  active_products: number;
  total_stock_value: number;
  low_stock_products: number;
}

export interface ApiErrorBody {
  code: string;
  message: string;
  sku?: string;
  available?: number;
}

export interface ApiErrorEnvelope {
  error: ApiErrorBody;
}
