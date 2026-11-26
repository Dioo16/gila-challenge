import type { CartItem, Order, Product, ProductSearchResult, Review, User } from '../types'

export function review(overrides: Partial<Review> = {}): Review {
  return { author: 'Nora Berg', rating: 5, comment: 'Solid', ...overrides }
}

export function product(overrides: Partial<Product> = {}): Product {
  return {
    id: 'p1',
    sku: 'AP-002',
    name: 'Air Purifier',
    description: 'HEPA air purifier',
    category: 'Home & Office',
    price: 189.99,
    stock: 16,
    weight_kg: 5.2,
    reviews: [],
    created_at: '2026-01-01T00:00:00.000Z',
    updated_at: '2026-01-01T00:00:00.000Z',
    ...overrides,
  }
}

export function user(overrides: Partial<User> = {}): User {
  return {
    id: 'u1',
    email: 'ada@example.com',
    name: 'Ada',
    role: 'customer',
    created_at: '',
    updated_at: '',
    ...overrides,
  }
}

export function order(overrides: Partial<Order> = {}): Order {
  const arrives = new Date(Date.now() + 14 * 24 * 60 * 60 * 1000).toISOString()
  return {
    id: 'order-100',
    user_id: 'u1',
    status: 'paid',
    payment_provider: 'stripe',
    idempotency_key: 'idem-1',
    subtotal: 20,
    shipping: 4,
    shipping_tax: 0.32,
    total: 24.32,
    delivery_days: 5,
    arrives_at: arrives,
    address: {
      line1: '1 Main St',
      city: 'Austin',
      region: 'TX',
      postal_code: '78701',
      country: 'US',
    },
    rated_product_ids: [],
    customer_email: 'ada@example.com',
    items: [
      {
        id: 'line-1',
        product_id: 'p1',
        sku: 'AP-002',
        name: 'Air Purifier',
        quantity: 1,
        unit_price: 20,
      },
    ],
    created_at: '2026-11-01T12:00:00.000Z',
    updated_at: '2026-11-01T12:00:00.000Z',
    ...overrides,
  }
}

export function searchResult(items: Product[], total = items.length): ProductSearchResult {
  return { items, total, page: 1, limit: 12, total_pages: 1 }
}

export function seedCart(items: CartItem[]) {
  localStorage.setItem('ecommerce.cart.v1', JSON.stringify(items))
}

export function readCart(): CartItem[] {
  const raw = localStorage.getItem('ecommerce.cart.v1')
  return raw ? (JSON.parse(raw) as CartItem[]) : []
}
