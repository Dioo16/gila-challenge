import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import type { CartItem, Product } from '../../types'

type CartContextValue = {
  items: CartItem[]
  addItem: (product: Product, quantity?: number) => void
  setQuantity: (productId: string, quantity: number) => void
  removeItem: (productId: string) => void
  clear: () => void
  itemCount: number
  subtotal: number
  replaceItems: (next: CartItem[] | ((current: CartItem[]) => CartItem[])) => void
}

const CartContext = createContext<CartContextValue | null>(null)
const STORAGE_KEY = 'ecommerce.cart.v1'

function isStoredLine(value: unknown): value is CartItem {
  if (!value || typeof value !== 'object') return false
  const line = value as { product?: { id?: unknown; price?: unknown; stock?: unknown }; quantity?: unknown }
  return (
    typeof line.product?.id === 'string' &&
    typeof line.product.price === 'number' &&
    typeof line.product.stock === 'number' &&
    typeof line.quantity === 'number' &&
    line.quantity > 0
  )
}

function readStoredCart(): CartItem[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    const parsed: unknown = raw ? JSON.parse(raw) : []
    if (!Array.isArray(parsed)) return []
    return parsed.filter(isStoredLine)
  } catch {
    return []
  }
}

export function CartProvider({ children }: { children: ReactNode }) {
  const [items, setItems] = useState<CartItem[]>(readStoredCart)

  useEffect(() => {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(items))
  }, [items])

  const value = useMemo<CartContextValue>(() => {
    const addItem = (product: Product, quantity = 1) => {
      setItems((prev) => {
        const existing = prev.find((i) => i.product.id === product.id)
        if (existing) {
          return prev.map((i) =>
            i.product.id === product.id
              ? { ...i, product, quantity: Math.min(product.stock, i.quantity + quantity) }
              : i,
          )
        }
        return [...prev, { product, quantity: Math.min(product.stock, quantity) }]
      })
    }

    const setQuantity = (productId: string, quantity: number) => {
      setItems((prev) =>
        prev
          .map((i) =>
            i.product.id === productId
              ? { ...i, quantity: Math.max(1, Math.min(i.product.stock, quantity)) }
              : i,
          )
          .filter((i) => i.quantity > 0),
      )
    }

    const removeItem = (productId: string) => {
      setItems((prev) => prev.filter((i) => i.product.id !== productId))
    }

    const clear = () => setItems([])
    const replaceItems = (next: CartItem[] | ((current: CartItem[]) => CartItem[])) => setItems(next)

    return {
      items,
      addItem,
      setQuantity,
      removeItem,
      clear,
      replaceItems,
      itemCount: items.reduce((sum, i) => sum + i.quantity, 0),
      subtotal: items.reduce((sum, i) => sum + i.product.price * i.quantity, 0),
    }
  }, [items])

  return <CartContext.Provider value={value}>{children}</CartContext.Provider>
}

export function useCart() {
  const ctx = useContext(CartContext)
  if (!ctx) throw new Error('useCart must be used within CartProvider')
  return ctx
}