import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { displayProductName, formatMoney, getProduct } from '../services/api/api'
import { AddToCart } from '../components/AddToCart'
import { ProductImage } from '../components/ProductImage'
import { RatingSummary, StarRow } from '../components/Rating'
import type { Product } from '../types'

export function ProductPage() {
  const { id } = useParams()
  const [result, setResult] = useState<{ id: string; product?: Product; error?: string } | null>(null)

  useEffect(() => {
    if (!id) return
    let cancelled = false
    getProduct(id)
      .then((product) => {
        if (!cancelled) setResult({ id, product })
      })
      .catch((err: Error) => {
        if (!cancelled) setResult({ id, error: err.message })
      })
    return () => {
      cancelled = true
    }
  }, [id])

  const current = result?.id === id ? result : null
  const error = current?.error ?? ''
  const product = current?.product

  if (error) return <p className="error-banner">{error}</p>
  if (!product) return <p>Loading product…</p>

  const lowStock = product.stock > 0 && product.stock <= 10

  return (
    <div className="pdp">
      <Link to="/" className="back-link">
        ← Back to results
      </Link>
      <div className="pdp-grid">
        <div className="pdp-media">
          <ProductImage product={product} variant="large" />
        </div>
        <div className="pdp-info">
          <p className="product-category">{product.category}</p>
          <h1>{displayProductName(product.name)}</h1>
          <RatingSummary reviews={product.reviews ?? []} />
          <p className="product-price large">{formatMoney(product.price)}</p>
          <p className={`stock-line ${product.stock === 0 ? 'out' : lowStock ? 'low' : ''}`}>
            {product.stock === 0
              ? 'Currently unavailable'
              : lowStock
                ? `Only ${product.stock} left in stock — order soon`
                : `${product.stock} in stock`}
          </p>
          <section className="product-description">
            <h2>Description</h2>
            <p>{product.description}</p>
          </section>
          <dl className="specs">
            <div>
              <dt>SKU</dt>
              <dd>{product.sku}</dd>
            </div>
            <div>
              <dt>Weight</dt>
              <dd>{product.weight_kg} kg</dd>
            </div>
          </dl>
          <AddToCart product={product} variant="typed" />
          <Link to="/cart" className="btn btn-primary wide pdp-buy">
            Go to cart
          </Link>
        </div>
      </div>
      {(product.reviews ?? []).length > 0 ? (
        <section className="review-section">
          <h2>Reviews</h2>
          <div className="review-list">
            {(product.reviews ?? []).map((review) => (
              <article key={`${review.author}-${review.comment}`} className="review-card">
                <h3>{review.author}</h3>
                <StarRow value={review.rating} />
                <p>{review.comment}</p>
              </article>
            ))}
          </div>
        </section>
      ) : null}
    </div>
  )
}