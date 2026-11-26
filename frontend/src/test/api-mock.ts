import { vi } from 'vitest'
import type {
  CheckoutResponse,
  Order,
  PaymentConfig,
  Product,
  ProductInput,
  ProductSearchResult,
  User,
} from '../types'

export const apiMock = {
  me: vi.fn<() => Promise<User>>(),
  searchProducts: vi.fn<(params: URLSearchParams) => Promise<ProductSearchResult>>(),
  getCategories: vi.fn<() => Promise<{ categories: string[] }>>(),
  getProduct: vi.fn<(id: string) => Promise<Product>>(),
  createProduct: vi.fn<(input: ProductInput) => Promise<Product>>(),
  updateProduct: vi.fn<(id: string, input: ProductInput) => Promise<Product>>(),
  deleteProduct: vi.fn<(id: string) => Promise<void>>(),
  getPaymentConfig: vi.fn<() => Promise<PaymentConfig>>(),
  checkout: vi.fn<
    (
      items: Array<{ product_id: string; quantity: number }>,
      email: string,
      idempotencyKey: string,
      address: { line1: string; city: string; region: string; postal_code: string; country: string },
      deliveryDays: number,
    ) => Promise<CheckoutResponse>
  >(),
  confirmOrder: vi.fn<(id: string) => Promise<Order>>(),
  listOrders: vi.fn<() => Promise<Order[]>>(),
  cancelOrder: vi.fn<(id: string) => Promise<Order>>(),
  refundOrder: vi.fn<(id: string) => Promise<Order>>(),
  rateOrder: vi.fn<(id: string, productId: string, rating: number, comment: string) => Promise<Order>>(),
}

export function resetApiMocks() {
  for (const fn of Object.values(apiMock)) fn.mockReset()
  apiMock.getCategories.mockResolvedValue({ categories: [] })
  apiMock.getPaymentConfig.mockResolvedValue({ provider: 'fake' })
  apiMock.listOrders.mockResolvedValue([])
  apiMock.searchProducts.mockResolvedValue({
    items: [],
    total: 0,
    page: 1,
    limit: 12,
    total_pages: 1,
  })
  apiMock.me.mockRejectedValue(new Error('unauthorized'))
}
