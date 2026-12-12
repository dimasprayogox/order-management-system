export interface ApiMeta {
  page: number;
  limit: number;
  total: number;
  total_pages: number;
}

export interface ApiErrorDetail {
  code: string;
  message: string;
  details?: Record<string, unknown>;
}

export interface ApiErrorResponse {
  error: ApiErrorDetail;
}

export type UserRole = 'ADMIN' | 'CUSTOMER';

export interface User {
  id: number;
  name: string;
  email: string;
  role: UserRole;
}

export interface Product {
  id: number;
  name: string;
  description: string | null;
  price: number;
  stock: number;
  created_at: string;
  updated_at: string;
}

export interface ProductInput {
  name: string;
  description: string | null;
  price: number;
  stock: number;
}

export type OrderStatus = 'COMPLETED' | 'CANCELLED';

export interface OrderUserSummary {
  id: number;
  name: string;
}

export interface OrderSummary {
  id: number;
  order_number: string;
  user: OrderUserSummary;
  total_items: number;
  total_amount: number;
  status: OrderStatus;
  created_at: string;
}

export interface OrderItemDetail {
  product_id: number;
  product_name: string;
  unit_price: number;
  quantity: number;
  subtotal: number;
}

export interface OrderDetail {
  id: number;
  order_number: string;
  user_id: number;
  user?: OrderUserSummary;
  items: OrderItemDetail[];
  total_items: number;
  total_amount: number;
  status: OrderStatus;
  created_at: string;
  updated_at: string;
  cancelled_at?: string | null;
}

export interface CreateOrderItemInput {
  product_id: number;
  quantity: number;
}

export interface CreateOrderInput {
  user_id: number;
  items: CreateOrderItemInput[];
}

export interface CancelOrderResult {
  id: number;
  status: OrderStatus;
  cancelled_at: string | null;
}
