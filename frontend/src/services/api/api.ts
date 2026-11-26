import { parseApiError } from '../../commons/errors'
import type {
  CheckoutResponse,
  Order,
  PaymentConfig,
  Product,
  ProductInput,
  ProductSearchResult,
  User,
} from '../../types'
import { getStoredToken } from '../token/token'

const API_BASE = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080'

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const token = getStoredToken()
  const headers: Record<string, string> = {
    ...(init?.body instanceof FormData ? {} : { 'Content-Type': 'application/json' }),
    ...(init?.headers as Record<string, string> | undefined),
  }
  if (token) headers.Authorization = `Bearer ${token}`

  const res = await fetch(`${API_BASE}${path}`, { ...init, headers })
  if (!res.ok) {
    let data: unknown
    try {
      data = await res.json()
    } catch {
      data = null
    }
    throw parseApiError(res.status, data)
  }
  if (res.status === 204) return undefined as T
  return res.json() as Promise<T>
}

export function me() {
  return request<User>('/api/auth/me')
}

export function searchProducts(params: URLSearchParams) {
  return request<ProductSearchResult>(`/api/products?${params.toString()}`)
}

export function getCategories() {
  return request<{ categories: string[] }>('/api/products/categories')
}

export function getProduct(id: string) {
  return request<Product>(`/api/products/${id}`)
}

export function createProduct(input: ProductInput) {
  return request<Product>('/api/products', {
    method: 'POST',
    body: JSON.stringify(input),
  })
}

export function updateProduct(id: string, input: ProductInput) {
  return request<Product>(`/api/products/${id}`, {
    method: 'PUT',
    body: JSON.stringify(input),
  })
}

export function deleteProduct(id: string) {
  return request<void>(`/api/products/${id}`, { method: 'DELETE' })
}

export function getPaymentConfig() {
  return request<PaymentConfig>('/api/checkout/config')
}

export function checkout(
  items: Array<{ product_id: string; quantity: number }>,
  email: string,
  idempotencyKey: string,
  address: { line1: string; city: string; region: string; postal_code: string; country: string },
  deliveryDays: number,
) {
  return request<CheckoutResponse>('/api/checkout', {
    method: 'POST',
    headers: { 'Idempotency-Key': idempotencyKey },
    body: JSON.stringify({
      items,
      customer_email: email,
      idempotency_key: idempotencyKey,
      delivery_days: deliveryDays,
      address,
    }),
  })
}

export function confirmOrder(id: string) {
  return request<Order>(`/api/orders/${id}/confirm`, { method: 'POST' })
}

export function listOrders() {
  return request<Order[]>('/api/orders')
}

export function cancelOrder(id: string) {
  return request<Order>(`/api/orders/${id}/cancel`, { method: 'POST' })
}

export function refundOrder(id: string) {
  return request<Order>(`/api/orders/${id}/refund`, { method: 'POST' })
}

export function rateOrder(id: string, productId: string, rating: number, comment: string) {
  return request<Order>(`/api/orders/${id}/rate`, {
    method: 'POST',
    body: JSON.stringify({ product_id: productId, rating, comment }),
  })
}

export function formatMoney(value: number) {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' }).format(value)
}

export function displayProductName(name: string) {
  return name.replace(/<[^>]*>/g, '').trim() || 'Untitled product'
}
