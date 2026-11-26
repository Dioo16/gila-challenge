export type Review = {
  author: string
  rating: number
  comment: string
}

export type Product = {
  id: string
  sku: string
  name: string
  description: string
  category: string
  price: number
  stock: number
  weight_kg: number
  image_url?: string
  reviews?: Review[]
  created_at: string
  updated_at: string
}

export type ProductInput = {
  sku: string
  name: string
  description: string
  category: string
  price: number
  stock: number
  weight_kg: number
}

export type ProductSearchResult = {
  items: Product[]
  total: number
  page: number
  limit: number
  total_pages: number
}

export type CartItem = {
  product: Product
  quantity: number
}

export type OrderItem = {
  id: string
  product_id: string
  sku: string
  name: string
  quantity: number
  unit_price: number
}

export type Order = {
  id: string
  user_id: string
  status: string
  payment_provider: string
  idempotency_key: string
  subtotal: number
  shipping: number
  shipping_tax: number
  total: number
  delivery_days: number
  arrives_at: string
  address: {
    line1: string
    city: string
    region: string
    postal_code: string
    country: string
  }
  rated_product_ids?: string[]
  customer_email: string
  items: OrderItem[]
  created_at: string
  updated_at: string
}

export type CheckoutResponse = {
  order: Order
  checkout_url?: string
  provider: string
}

export type PaymentConfig = {
  provider: string
}

export type User = {
  id: string
  email: string
  name: string
  role: 'customer' | 'admin'
  created_at: string
  updated_at: string
}