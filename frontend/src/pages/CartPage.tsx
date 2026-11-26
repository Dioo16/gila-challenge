import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { ProductImage } from '../components/ProductImage'
import { checkout, displayProductName, formatMoney, getPaymentConfig, getProduct } from '../services/api/api'
import { useAuth } from '../services/auth/auth'
import { useCart } from '../services/cart/cart'
import { addBusinessDays, quoteShipping } from '../services/cart/shipping'
import type { Product } from '../types'

function QuantityField({
  value,
  max,
  onChange,
}: {
  value: number
  max: number
  onChange: (quantity: number) => void
}) {
  const [text, setText] = useState(String(value))

  useEffect(() => {
    setText(String(value))
  }, [value])

  return (
    <label>
      Quantity
      <input
        type="text"
        inputMode="numeric"
        value={text}
        onChange={(e) => {
          const next = e.target.value.replace(/\D/g, '').replace(/^0+/, '')
          setText(next)
          if (next === '') return
          const amount = Math.max(1, Math.min(max, Number(next)))
          if (String(amount) !== next) setText(String(amount))
          onChange(amount)
        }}
        onBlur={() => {
          if (text === '') setText(String(value))
        }}
      />
    </label>
  )
}

export function CartPage() {
  const { items, setQuantity, removeItem, clear, subtotal, itemCount, replaceItems } = useCart()
  const { user } = useAuth()
  const [email, setEmail] = useState('')
  const [provider, setProvider] = useState('fake')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const [deliveryDays, setDeliveryDays] = useState(5)
  const [line1, setLine1] = useState('')
  const [city, setCity] = useState('')
  const [region, setRegion] = useState('')
  const [postalCode, setPostalCode] = useState('')
  const [country, setCountry] = useState('United States')
  const navigate = useNavigate()
  const itemsRef = useRef(items)
  const replaceRef = useRef(replaceItems)

  useEffect(() => {
    itemsRef.current = items
    replaceRef.current = replaceItems
  })

  useEffect(() => {
    let cancelled = false
    const snapshot = itemsRef.current
    if (snapshot.length === 0) return
    void (async () => {
      const freshById = new Map<string, Product | null>()
      for (const item of snapshot) {
        try {
          const fresh = await getProduct(item.product.id)
          freshById.set(item.product.id, fresh.stock > 0 ? fresh : null)
        } catch {
          freshById.set(item.product.id, null)
        }
      }
      if (cancelled) return
      replaceRef.current((current) =>
        current.flatMap((item) => {
          if (!freshById.has(item.product.id)) return [item]
          const fresh = freshById.get(item.product.id)
          if (!fresh) return []
          return [{ product: fresh, quantity: Math.min(item.quantity, fresh.stock) }]
        }),
      )
    })()
    return () => {
      cancelled = true
    }
  }, [])

  useEffect(() => {
    if (user?.email) setEmail(user.email)
  }, [user])

  useEffect(() => {
    getPaymentConfig()
      .then((cfg) => setProvider(cfg.provider))
      .catch(() => setProvider('fake'))
  }, [])

  const onCheckout = async (e: FormEvent) => {
    e.preventDefault()
    if (items.length === 0) return
    setLoading(true)
    setError('')
    try {
      const idempotencyKey = crypto.randomUUID()
      const res = await checkout(
        items.map((i) => ({ product_id: i.product.id, quantity: i.quantity })),
        email,
        idempotencyKey,
        { line1, city, region, postal_code: postalCode, country },
        deliveryDays,
      )
      if (res.provider === 'fake') {
        clear()
      }
      if (res.checkout_url) {
        if (res.provider === 'fake') {
          navigate(`/checkout/success?order_id=${res.order.id}&provider=fake`)
        } else {
          window.location.href = res.checkout_url
        }
      } else {
        clear()
        navigate(`/checkout/success?order_id=${res.order.id}`)
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Checkout failed')
    } finally {
      setLoading(false)
    }
  }

  if (items.length === 0) {
    return (
      <div className="empty-cart">
        <h1>Your cart is empty</h1>
        <p>Browse the catalog and add products to continue.</p>
        <Link to="/" className="btn btn-primary">
          Continue shopping
        </Link>
      </div>
    )
  }

  const weight = items.reduce((sum, item) => sum + (item.product.weight_kg || 0) * item.quantity, 0)
  const { shipping, shippingTax } = quoteShipping(weight, deliveryDays)
  const arrival = addBusinessDays(deliveryDays)

  return (
    <div className="cart-layout">
      <section className="cart-items">
        <h1>Shopping cart ({itemCount})</h1>
        {items.map((item) => (
          <div key={item.product.id} className="cart-row">
            <ProductImage product={item.product} variant="small" />
            <div className="cart-row-info">
              <Link to={`/products/${item.product.id}`}>{displayProductName(item.product.name)}</Link>
              <p className="muted">{item.product.sku}</p>
              <p className={`stock-line ${item.product.stock <= 10 ? 'low' : ''}`}>
                {item.product.stock} available
              </p>
              <div className="cart-actions">
                <QuantityField
                  value={item.quantity}
                  max={item.product.stock}
                  onChange={(quantity) => setQuantity(item.product.id, quantity)}
                />
                <button type="button" className="btn-link" onClick={() => removeItem(item.product.id)}>
                  Remove
                </button>
              </div>
            </div>
            <div className="cart-row-price">{formatMoney(item.product.price * item.quantity)}</div>
          </div>
        ))}
      </section>

      <aside className="cart-summary">
        <h2>Order summary</h2>
        <div className="summary-line compact">
          <span>Subtotal</span>
          <strong>{formatMoney(subtotal)}</strong>
        </div>
        <div className="summary-line compact">
          <span>Shipping</span>
          <strong>{formatMoney(shipping)}</strong>
        </div>
        <div className="summary-line compact">
          <span>Shipping tax</span>
          <strong>{formatMoney(shippingTax)}</strong>
        </div>
        <div className="summary-line">
          <span>Total</span>
          <strong>{formatMoney(subtotal + shipping + shippingTax)}</strong>
        </div>
        <p className="muted">Arrives {arrival.toLocaleDateString()} · {deliveryDays} business days</p>
        <form onSubmit={onCheckout} className="checkout-form">
          <fieldset className="delivery-choice">
            <legend>Delivery time</legend>
            <label>
              <input type="radio" name="delivery" checked={deliveryDays === 5} onChange={() => setDeliveryDays(5)} />
              5 business days
            </label>
            <label>
              <input type="radio" name="delivery" checked={deliveryDays === 2} onChange={() => setDeliveryDays(2)} />
              2 business days
            </label>
          </fieldset>
          <label>
            Address
            <input value={line1} onChange={(e) => setLine1(e.target.value)} required placeholder="Street address" />
          </label>
          <label>
            City
            <input value={city} onChange={(e) => setCity(e.target.value)} required />
          </label>
          <label>
            State
            <input value={region} onChange={(e) => setRegion(e.target.value)} />
          </label>
          <label>
            Postal code
            <input value={postalCode} onChange={(e) => setPostalCode(e.target.value)} required />
          </label>
          <label>
            Country
            <input value={country} onChange={(e) => setCountry(e.target.value)} required />
          </label>
          <label>
            Email (optional)
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="you@example.com"
            />
          </label>
          <button type="submit" className="btn btn-primary wide" disabled={loading}>
            {loading ? 'Processing…' : provider === 'stripe' ? 'Pay with Stripe' : 'Place order'}
          </button>
        </form>
        {error ? <p className="error-banner">{error}</p> : null}
        <p className="muted">Payment provider: {provider}</p>
      </aside>
    </div>
  )
}