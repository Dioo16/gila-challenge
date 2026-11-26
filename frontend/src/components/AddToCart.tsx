import { useEffect, useState } from 'react'
import { useCart } from '../services/cart/cart'
import type { Product } from '../types'

export function AddToCart({ product, variant = 'stepper' }: { product: Product; variant?: 'stepper' | 'typed' }) {
  const { items, addItem, setQuantity, removeItem } = useCart()
  const quantity = items.find((item) => item.product.id === product.id)?.quantity ?? 0

  if (variant === 'typed') {
    return <TypedQuantity product={product} quantity={quantity} addItem={addItem} setQuantity={setQuantity} />
  }

  if (quantity === 0) {
    return (
      <button type="button" className="cart-add" disabled={product.stock === 0} onClick={() => addItem(product, 1)}>
        Add to cart
      </button>
    )
  }

  const atStock = quantity >= product.stock

  return (
    <div className="qty-stepper" role="group" aria-label="Quantity">
      <button
        type="button"
        aria-label="Decrease quantity"
        onClick={() => (quantity <= 1 ? removeItem(product.id) : setQuantity(product.id, quantity - 1))}
      >
        −
      </button>
      <span>{quantity} in your cart</span>
      <button type="button" aria-label="Increase quantity" disabled={atStock} onClick={() => setQuantity(product.id, quantity + 1)}>
        +
      </button>
    </div>
  )
}

function TypedQuantity({
  product,
  quantity,
  addItem,
  setQuantity,
}: {
  product: Product
  quantity: number
  addItem: (product: Product, quantity?: number) => void
  setQuantity: (productId: string, quantity: number) => void
}) {
  const [qty, setQty] = useState(String(quantity > 0 ? quantity : 1))

  useEffect(() => {
    setQty(String(quantity > 0 ? quantity : 1))
  }, [product.id, quantity])

  const apply = () => {
    const amount = Math.min(product.stock, Math.max(1, Number(qty) || 1))
    setQty(String(amount))
    if (quantity === 0) addItem(product, amount)
    else setQuantity(product.id, amount)
  }

  return (
    <div className="qty-row">
      <label>
        Quantity
        <input
          type="text"
          inputMode="numeric"
          value={qty}
          disabled={product.stock === 0}
          onChange={(e) => setQty(e.target.value.replace(/\D/g, '').replace(/^0+/, ''))}
          onBlur={() => {
            if (qty === '') setQty('1')
          }}
        />
      </label>
      <button type="button" className="cart-add" disabled={product.stock === 0} onClick={apply}>
        {quantity === 0 ? 'Add to cart' : 'Update quantity'}
      </button>
    </div>
  )
}
