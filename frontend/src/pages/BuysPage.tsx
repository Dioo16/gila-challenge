import { useEffect, useRef, useState } from 'react'
import { cancelOrder, displayProductName, formatMoney, listOrders, rateOrder, refundOrder } from '../services/api/api'
import type { Order } from '../types'

function hasArrival(order: Order) {
  const time = new Date(order.arrives_at).getTime()
  return Number.isFinite(time) && new Date(order.arrives_at).getFullYear() > 2000
}

function canCancel(order: Order) {
  if (order.status !== 'pending' && order.status !== 'paid') return false
  if (!hasArrival(order)) return false
  return new Date(order.arrives_at).getTime() > Date.now()
}

export function BuysPage() {
  const [orders, setOrders] = useState<Order[]>([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [busy, setBusy] = useState('')
  const [refundTarget, setRefundTarget] = useState<Order | null>(null)
  const [cancelTarget, setCancelTarget] = useState<Order | null>(null)

  useEffect(() => {
    listOrders()
      .then(setOrders)
      .catch((err: Error) => setError(err.message))
      .finally(() => setLoading(false))
  }, [])

  const replaceOrder = (updated: Order) => {
    setOrders((current) => current.map((order) => (order.id === updated.id ? updated : order)))
  }

  const confirmRefund = async () => {
    if (!refundTarget) return
    const id = refundTarget.id
    setRefundTarget(null)
    setBusy(id)
    setError('')
    try {
      replaceOrder(await refundOrder(id))
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Refund failed')
    } finally {
      setBusy('')
    }
  }

  const confirmCancel = async () => {
    if (!cancelTarget) return
    const id = cancelTarget.id
    setCancelTarget(null)
    setBusy(id)
    setError('')
    try {
      replaceOrder(await cancelOrder(id))
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Cancel failed')
    } finally {
      setBusy('')
    }
  }

  if (loading) return <p>Loading orders…</p>
  if (error && orders.length === 0) return <p className="error-banner">{error}</p>

  return (
    <section className="buys-page">
      <h1>Your orders</h1>
      {error ? <p className="error-banner">{error}</p> : null}
      {orders.length === 0 ? <p>You have not placed an order yet.</p> : null}
      <div className="order-list">
        {orders.map((order) => (
          <article key={order.id} className="order-card">
            <header>
              <div>
                <p className="muted">{new Date(order.created_at).toLocaleString()}</p>
                <h2>Order {order.id.slice(0, 8)}</h2>
              </div>
              <span className={`order-status ${order.status}`}>{order.status}</span>
            </header>
            {order.address?.line1 ? (
              <p className="order-meta">
                {order.address.line1}, {order.address.city}
                {order.address.region ? ` ${order.address.region}` : ''} {order.address.postal_code}, {order.address.country}
              </p>
            ) : null}
            {hasArrival(order) ? (
              <p className="order-meta">
                Arrives {new Date(order.arrives_at).toLocaleDateString()} · {order.delivery_days} business days
              </p>
            ) : null}
            <ul>
              {order.items.map((item) => (
                <li key={item.id}>
                  <div>
                    {displayProductName(item.name)} × {item.quantity}
                    {order.status === 'paid' && !(order.rated_product_ids ?? []).includes(item.product_id) ? (
                      <RateProduct
                        disabled={busy === `${order.id}:${item.product_id}`}
                        onRate={async (rating, comment) => {
                          setBusy(`${order.id}:${item.product_id}`)
                          setError('')
                          try {
                            replaceOrder(await rateOrder(order.id, item.product_id, rating, comment))
                          } catch (err) {
                            setError(err instanceof Error ? err.message : 'Rating failed')
                          } finally {
                            setBusy('')
                          }
                        }}
                      />
                    ) : null}
                    {order.status === 'paid' && (order.rated_product_ids ?? []).includes(item.product_id) ? (
                      <p className="order-meta">Rated</p>
                    ) : null}
                  </div>
                  <span>{formatMoney(item.unit_price * item.quantity)}</span>
                </li>
              ))}
            </ul>
            <div className="summary-line compact">
              <span>Subtotal</span>
              <span>{formatMoney(order.subtotal || order.total)}</span>
            </div>
            <div className="summary-line compact">
              <span>Shipping</span>
              <span>{formatMoney(order.shipping || 0)}</span>
            </div>
            <div className="summary-line compact">
              <span>Shipping tax</span>
              <span>{formatMoney(order.shipping_tax || 0)}</span>
            </div>
            <p className="order-total">
              Total <strong>{formatMoney(order.total)}</strong>
            </p>
            <div className="order-actions">
              {canCancel(order) ? (
                <button type="button" className="btn" disabled={busy === order.id} onClick={() => setCancelTarget(order)}>
                  {busy === order.id ? 'Cancelling…' : 'Cancel order'}
                </button>
              ) : null}
              {order.status === 'paid' && order.payment_provider === 'stripe' ? (
                <button type="button" className="btn btn-primary" disabled={busy === order.id} onClick={() => setRefundTarget(order)}>
                  {busy === order.id ? 'Refunding…' : 'Refund payment'}
                </button>
              ) : null}
            </div>
          </article>
        ))}
      </div>
      {refundTarget ? (
        <OrderConfirmDialog
          order={refundTarget}
          title="Refund this payment?"
          message="Stripe will return the money to the card."
          totalLabel="Total refund"
          confirmLabel="Confirm refund"
          onDismiss={() => setRefundTarget(null)}
          onConfirm={() => void confirmRefund()}
        />
      ) : null}
      {cancelTarget ? (
        <OrderConfirmDialog
          order={cancelTarget}
          title="Cancel this order?"
          message={
            cancelTarget.status === 'paid'
              ? 'Stripe will return the money to the card.'
              : 'This order will not arrive.'
          }
          totalLabel={cancelTarget.status === 'paid' ? 'Total refund' : 'Order total'}
          confirmLabel="Confirm cancel"
          onDismiss={() => setCancelTarget(null)}
          onConfirm={() => void confirmCancel()}
        />
      ) : null}
    </section>
  )
}

function OrderConfirmDialog({
  order,
  title,
  message,
  totalLabel,
  confirmLabel,
  onDismiss,
  onConfirm,
}: {
  order: Order
  title: string
  message: string
  totalLabel: string
  confirmLabel: string
  onDismiss: () => void
  onConfirm: () => void
}) {
  const dialogRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    dialogRef.current?.focus()
  }, [])

  return (
    <div className="confirm-backdrop" onMouseDown={onDismiss}>
      <div
        ref={dialogRef}
        tabIndex={-1}
        className="confirm-dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby="order-confirm-title"
        onMouseDown={(event) => event.stopPropagation()}
        onKeyDown={(event) => {
          if (event.key === 'Escape') onDismiss()
        }}
      >
        <h2 id="order-confirm-title">{title}</h2>
        <p>{message}</p>
        <table className="refund-table">
          <caption>Order {order.id.slice(0, 8)}</caption>
          <thead>
            <tr>
              <th scope="col">Item</th>
              <th scope="col">Amount</th>
            </tr>
          </thead>
          <tbody>
            {order.items.map((item) => (
              <tr key={item.id}>
                <td>
                  {displayProductName(item.name)} × {item.quantity}
                </td>
                <td>{formatMoney(item.unit_price * item.quantity)}</td>
              </tr>
            ))}
            <tr>
              <th scope="row">Subtotal</th>
              <td>{formatMoney(order.subtotal || order.total)}</td>
            </tr>
            <tr>
              <th scope="row">Shipping</th>
              <td>{formatMoney(order.shipping || 0)}</td>
            </tr>
            <tr>
              <th scope="row">Shipping tax</th>
              <td>{formatMoney(order.shipping_tax || 0)}</td>
            </tr>
          </tbody>
          <tfoot>
            <tr>
              <th scope="row">{totalLabel}</th>
              <td>{formatMoney(order.total)}</td>
            </tr>
          </tfoot>
        </table>
        <div className="order-actions">
          <button type="button" className="btn" onClick={onDismiss}>
            Cancel
          </button>
          <button type="button" className="btn btn-primary" onClick={onConfirm}>
            {confirmLabel}
          </button>
        </div>
      </div>
    </div>
  )
}

function RateProduct({
  disabled,
  onRate,
}: {
  disabled: boolean
  onRate: (rating: number, comment: string) => Promise<void>
}) {
  const [rating, setRating] = useState(5)
  const [comment, setComment] = useState('')

  return (
    <form
      className="rate-row"
      onSubmit={(e) => {
        e.preventDefault()
        void onRate(rating, comment)
      }}
    >
      <label>
        Rating
        <select value={rating} onChange={(e) => setRating(Number(e.target.value))}>
          {[5, 4, 3, 2, 1].map((value) => (
            <option key={value} value={value}>
              {value} stars
            </option>
          ))}
        </select>
      </label>
      <input value={comment} onChange={(e) => setComment(e.target.value)} placeholder="Comment (optional)" />
      <button type="submit" className="btn" disabled={disabled}>
        Rate
      </button>
    </form>
  )
}
