import { useEffect, useRef, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { cancelOrder, confirmOrder, displayProductName, formatMoney } from '../services/api/api'
import { useCart } from '../services/cart/cart'
import type { Order } from '../types'

export function CheckoutSuccessPage() {
  const [params] = useSearchParams()
  const orderId = params.get('order_id')
  const [order, setOrder] = useState<Order | null>(null)
  const [error, setError] = useState('')
  const { clear } = useCart()
  const clearCart = useRef(clear)

  useEffect(() => {
    clearCart.current = clear
  }, [clear])

  useEffect(() => {
    if (!orderId) {
      setError('Missing order id')
      return
    }
    confirmOrder(orderId)
      .then((paid) => {
        if (paid.status === 'paid') clearCart.current()
        setOrder(paid)
      })
      .catch((err: Error) => setError(err.message))
  }, [orderId])

  if (error) return <p className="error-banner">{error}</p>
  if (!order) return <p>Confirming your order…</p>

  return (
    <div className="result-card">
      <h1>Thank you</h1>
      <p>
        Order <strong>{order.id}</strong> is <strong>{order.status}</strong>.
      </p>
      <ul className="order-lines">
        {order.items.map((item) => (
          <li key={item.id}>
            <span>
              {displayProductName(item.name)} × {item.quantity}
            </span>
            <span>{formatMoney(item.unit_price * item.quantity)}</span>
          </li>
        ))}
      </ul>
      <p className="product-price">Total {formatMoney(order.total)}</p>
      <Link to="/" className="btn btn-primary">
        Continue shopping
      </Link>
    </div>
  )
}

export function CheckoutCancelPage() {
  const [params] = useSearchParams()
  const orderId = params.get('order_id')
  const [message, setMessage] = useState('Checkout cancelled. Reserved stock is being released.')

  useEffect(() => {
    if (!orderId) return
    cancelOrder(orderId)
      .then((order) => setMessage(`Order ${order.id} marked as ${order.status}.`))
      .catch((err: Error) => setMessage(err.message))
  }, [orderId])

  return (
    <div className="result-card">
      <h1>Checkout cancelled</h1>
      <p>{message}</p>
      <Link to="/cart" className="btn btn-primary">
        Return to cart
      </Link>
    </div>
  )
}