import { Link } from 'react-router-dom'
import { displayProductName, formatMoney } from '../services/api/api'
import type { Product } from '../types'
import { AddToCart } from './AddToCart'
import { ProductImage } from './ProductImage'
import { StarRow, averageRating } from './Rating'

export function ProductCard({ product }: { product: Product }) {
  const lowStock = product.stock > 0 && product.stock <= 10

  return (
    <article className="product-card">
      <Link to={`/products/${product.id}`} className="product-media" aria-label={displayProductName(product.name)}>
        <ProductImage product={product} />
      </Link>
      <div className="product-body">
        <p className="product-category">{product.category}</p>
        <h3>
          <Link to={`/products/${product.id}`}>{displayProductName(product.name)}</Link>
        </h3>
        <p className="product-price">{formatMoney(product.price)}</p>
        {(product.reviews ?? []).length > 0 ? (
          <p className="card-rating">
            <span className="card-rating-score">{averageRating(product.reviews ?? []).toFixed(1)}</span>
            <StarRow value={averageRating(product.reviews ?? [])} />
            <span className="card-rating-count">({(product.reviews ?? []).length})</span>
          </p>
        ) : null}
        <p className={`stock-line ${product.stock === 0 ? 'out' : lowStock ? 'low' : ''}`}>
          {product.stock === 0 ? 'Out of stock' : lowStock ? `Only ${product.stock} left` : 'In stock'}
        </p>
        <AddToCart product={product} />
      </div>
    </article>
  )
}