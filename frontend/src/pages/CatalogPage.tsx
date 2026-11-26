import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { getCategories, searchProducts } from '../services/api/api'
import { ProductCard } from '../components/ProductCard'
import { StarRow } from '../components/Rating'
import type { Product } from '../types'

const WEIGHT_MIN = 0
const WEIGHT_MAX = 40

function pageNumber(raw: string | null) {
  const page = Number(raw ?? '1')
  if (!Number.isInteger(page) || page < 1) return 1
  return page
}

function WeightFilter({
  min,
  max,
  onCommit,
}: {
  min: number
  max: number
  onCommit: (min: number, max: number) => void
}) {
  const [low, setLow] = useState(min)
  const [high, setHigh] = useState(max)

  useEffect(() => {
    setLow(min)
    setHigh(max)
  }, [min, max])

  const span = WEIGHT_MAX - WEIGHT_MIN
  const lowPct = ((low - WEIGHT_MIN) / span) * 100
  const highPct = ((high - WEIGHT_MIN) / span) * 100

  return (
    <div className="filter-group">
      <h3>Weight</h3>
      <p className="filter-range-label">
        {low.toFixed(1)} kg – {high.toFixed(1)} kg
      </p>
      <div className="range-slider">
        <div
          className="range-track"
          style={{
            background: `linear-gradient(to right, #d5d9d9 ${lowPct}%, var(--accent) ${lowPct}%, var(--accent) ${highPct}%, #d5d9d9 ${highPct}%)`,
          }}
        />
        <input
          type="range"
          min={WEIGHT_MIN}
          max={WEIGHT_MAX}
          step={0.1}
          value={low}
          aria-label="Minimum weight"
          onChange={(e) => {
            const next = Math.min(Number(e.target.value), high)
            setLow(next)
            onCommit(next, high)
          }}
        />
        <input
          type="range"
          min={WEIGHT_MIN}
          max={WEIGHT_MAX}
          step={0.1}
          value={high}
          aria-label="Maximum weight"
          onChange={(e) => {
            const next = Math.max(Number(e.target.value), low)
            setHigh(next)
            onCommit(low, next)
          }}
        />
      </div>
    </div>
  )
}

export function CatalogPage() {
  const [params, setParams] = useSearchParams()
  const [items, setItems] = useState<Product[]>([])
  const [categories, setCategories] = useState<string[]>([])
  const [total, setTotal] = useState(0)
  const [totalPages, setTotalPages] = useState(1)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  const q = params.get('q') ?? ''
  const category = params.get('category') ?? ''
  const page = pageNumber(params.get('page'))
  const inStock = params.get('in_stock') === 'true'
  const minPrice = params.get('min_price') ?? ''
  const maxPrice = params.get('max_price') ?? ''
  const minRating = params.get('min_rating') ?? ''
  const minWeight = params.get('min_weight') ?? ''
  const maxWeight = params.get('max_weight') ?? ''

  useEffect(() => {
    getCategories()
      .then((res) => setCategories(res.categories))
      .catch(() => setCategories([]))
  }, [])

  useEffect(() => {
    const query = new URLSearchParams()
    if (q) query.set('q', q)
    if (category) query.set('category', category)
    if (inStock) query.set('in_stock', 'true')
    if (minPrice) query.set('min_price', minPrice)
    if (maxPrice) query.set('max_price', maxPrice)
    if (minRating) query.set('min_rating', minRating)
    if (minWeight) query.set('min_weight', minWeight)
    if (maxWeight) query.set('max_weight', maxWeight)
    query.set('page', String(page))
    query.set('limit', '12')

    let cancelled = false
    setLoading(true)
    setError('')
    searchProducts(query)
      .then((res) => {
        if (cancelled) return
        setItems(res.items)
        setTotal(res.total)
        setTotalPages(res.total_pages || 1)
      })
      .catch((err: Error) => {
        if (!cancelled) setError(err.message)
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [q, category, page, inStock, minPrice, maxPrice, minRating, minWeight, maxWeight])

  const updateFilter = (key: string, value: string) => {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    next.delete('page')
    setParams(next)
  }

  return (
    <div className="catalog-layout">
      <aside className="filters">
        <h2>Filters</h2>
        <label>
          Category
          <select value={category} onChange={(e) => updateFilter('category', e.target.value)}>
            <option value="">All categories</option>
            {categories.map((c) => (
              <option key={c} value={c}>
                {c}
              </option>
            ))}
          </select>
        </label>
        <label>
          Min price
          <input
            type="number"
            min="0"
            step="0.01"
            value={minPrice}
            onChange={(e) => updateFilter('min_price', e.target.value)}
          />
        </label>
        <label>
          Max price
          <input
            type="number"
            min="0"
            step="0.01"
            value={maxPrice}
            onChange={(e) => updateFilter('max_price', e.target.value)}
          />
        </label>
        <label className="checkbox">
          <input
            type="checkbox"
            checked={inStock}
            onChange={(e) => updateFilter('in_stock', e.target.checked ? 'true' : '')}
          />
          In stock only
        </label>
        <fieldset className="filter-group">
          <h3>Customer reviews</h3>
          <label className="filter-option">
            <input
              type="radio"
              name="min_rating"
              checked={minRating === ''}
              onChange={() => updateFilter('min_rating', '')}
            />
            All
          </label>
          {[4, 3, 2, 1].map((stars) => (
            <label key={stars} className="filter-option">
              <input
                type="radio"
                name="min_rating"
                checked={minRating === String(stars)}
                onChange={() => updateFilter('min_rating', String(stars))}
              />
              <StarRow value={stars} />
              <span>& up</span>
            </label>
          ))}
        </fieldset>
        <WeightFilter
          min={minWeight === '' ? WEIGHT_MIN : Number(minWeight)}
          max={maxWeight === '' ? WEIGHT_MAX : Number(maxWeight)}
          onCommit={(low, high) => {
            const next = new URLSearchParams(params)
            if (low <= WEIGHT_MIN) next.delete('min_weight')
            else next.set('min_weight', low.toFixed(1))
            if (high >= WEIGHT_MAX) next.delete('max_weight')
            else next.set('max_weight', high.toFixed(1))
            next.delete('page')
            setParams(next)
          }}
        />
      </aside>

      <section>
        <div className="section-heading">
          <div>
            <h1>{q ? `Results for “${q}”` : 'Shop products'}</h1>
            <p>{total} products</p>
          </div>
        </div>

        {error ? <p className="error-banner">{error}</p> : null}
        {loading ? <p>Loading products…</p> : null}

        {!loading && items.length === 0 ? <p>No products match your filters.</p> : null}

        <div className="product-grid">
          {items.map((product) => (
            <ProductCard key={product.id} product={product} />
          ))}
        </div>

        <div className="pagination">
          <button
            type="button"
            disabled={page <= 1}
            onClick={() => {
              const next = new URLSearchParams(params)
              next.set('page', String(page - 1))
              setParams(next)
            }}
          >
            Previous
          </button>
          <span>
            Page {page} of {totalPages}
          </span>
          <button
            type="button"
            disabled={page >= totalPages}
            onClick={() => {
              const next = new URLSearchParams(params)
              next.set('page', String(page + 1))
              setParams(next)
            }}
          >
            Next
          </button>
        </div>
      </section>
    </div>
  )
}