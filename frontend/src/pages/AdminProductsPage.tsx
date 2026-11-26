import { useEffect, useState, type FormEvent } from 'react'
import {
  createProduct,
  deleteProduct,
  displayProductName,
  formatMoney,
  searchProducts,
  updateProduct,
} from '../services/api/api'
import type { Product, ProductInput } from '../types'

const emptyForm: ProductInput = {
  sku: '',
  name: '',
  description: '',
  category: '',
  price: 0,
  stock: 0,
  weight_kg: 0,
}

export function AdminProductsPage() {
  const [items, setItems] = useState<Product[]>([])
  const [form, setForm] = useState<ProductInput>(emptyForm)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [q, setQ] = useState('')

  const load = async (query = q) => {
    const params = new URLSearchParams({ limit: '50', page: '1' })
    if (query) params.set('q', query)
    const res = await searchProducts(params)
    setItems(res.items)
  }

  useEffect(() => {
    load().catch((err: Error) => setError(err.message))
  }, [])

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    setMessage('')
    try {
      if (editingId) {
        await updateProduct(editingId, form)
        setMessage('Product updated')
      } else {
        await createProduct(form)
        setMessage('Product created')
      }
      setForm(emptyForm)
      setEditingId(null)
      await load()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Save failed')
    }
  }

  const onEdit = (product: Product) => {
    setEditingId(product.id)
    setForm({
      sku: product.sku,
      name: product.name,
      description: product.description,
      category: product.category,
      price: product.price,
      stock: product.stock,
      weight_kg: product.weight_kg,
    })
  }

  const onDelete = async (id: string) => {
    if (!confirm('Delete this product?')) return
    try {
      await deleteProduct(id)
      await load()
      setMessage('Product deleted')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Delete failed')
    }
  }

  return (
    <div className="admin-layout">
      <div className="section-heading">
        <div>
          <h1>Product admin</h1>
          <p>CRUD for catalog management. Bulk CSV import is handled by scripts/import_csv.sh.</p>
        </div>
      </div>

      {error ? <p className="error-banner">{error}</p> : null}
      {message ? <p className="success-banner">{message}</p> : null}

      <div className="admin-grid">
        <form className="admin-form" onSubmit={onSubmit}>
          <h2>{editingId ? 'Edit product' : 'Create product'}</h2>
          <label>
            SKU
            <input value={form.sku} onChange={(e) => setForm({ ...form, sku: e.target.value })} required />
          </label>
          <label>
            Name
            <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required />
          </label>
          <label>
            Category
            <input value={form.category} onChange={(e) => setForm({ ...form, category: e.target.value })} />
          </label>
          <label>
            Description
            <textarea
              value={form.description}
              onChange={(e) => setForm({ ...form, description: e.target.value })}
            />
          </label>
          <div className="form-row">
            <label>
              Price
              <input
                type="number"
                min="0"
                step="0.01"
                value={form.price}
                onChange={(e) => setForm({ ...form, price: Number(e.target.value) })}
                required
              />
            </label>
            <label>
              Stock
              <input
                type="number"
                min="0"
                value={form.stock}
                onChange={(e) => setForm({ ...form, stock: Number(e.target.value) })}
                required
              />
            </label>
            <label>
              Weight (kg)
              <input
                type="number"
                min="0"
                step="0.001"
                value={form.weight_kg}
                onChange={(e) => setForm({ ...form, weight_kg: Number(e.target.value) })}
              />
            </label>
          </div>
          <div className="form-actions">
            <button type="submit" className="btn btn-primary">
              {editingId ? 'Save changes' : 'Create'}
            </button>
            {editingId ? (
              <button
                type="button"
                className="btn"
                onClick={() => {
                  setEditingId(null)
                  setForm(emptyForm)
                }}
              >
                Cancel
              </button>
            ) : null}
          </div>
        </form>

        <div className="admin-side">
          <div className="import-box">
            <h2>CSV import</h2>
            <p className="muted">
              Product seeding is an ops concern. Run{' '}
              <code>./scripts/import_csv.sh</code> against MongoDB. Unsafe HTML/script rows are rejected.
            </p>
          </div>

          <div className="admin-list">
            <div className="list-toolbar">
              <h2>Catalog</h2>
              <form
                onSubmit={(e) => {
                  e.preventDefault()
                  load().catch((err: Error) => setError(err.message))
                }}
              >
                <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Filter products" />
              </form>
            </div>
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Name</th>
                    <th>SKU</th>
                    <th>Price</th>
                    <th>Stock</th>
                    <th />
                  </tr>
                </thead>
                <tbody>
                  {items.map((p) => (
                    <tr key={p.id}>
                      <td>{displayProductName(p.name)}</td>
                      <td>{p.sku}</td>
                      <td>{formatMoney(p.price)}</td>
                      <td>{p.stock}</td>
                      <td className="table-actions">
                        <button type="button" className="btn-link" onClick={() => onEdit(p)}>
                          Edit
                        </button>
                        <button type="button" className="btn-link danger" onClick={() => onDelete(p.id)}>
                          Delete
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
