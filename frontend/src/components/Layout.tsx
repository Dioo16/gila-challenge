import { Link, NavLink, Outlet, useNavigate, useSearchParams } from 'react-router-dom'
import { useEffect, useState, type FormEvent, type KeyboardEvent } from 'react'
import { getCategories, searchProducts } from '../services/api/api'
import { useAuth } from '../services/auth/auth'
import { useCart } from '../services/cart/cart'
import type { Product } from '../types'

function suggestionNames(items: Product[]) {
  const names: string[] = []
  const seen = new Set<string>()
  for (const item of items) {
    const name = item.name.trim()
    const key = name.toLowerCase()
    if (!name || seen.has(key)) continue
    seen.add(key)
    names.push(name)
  }
  return names
}

export function Layout() {
  const { itemCount } = useCart()
  const { user, isAdmin } = useAuth()
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const [q, setQ] = useState(params.get('q') ?? '')
  const [category, setCategory] = useState(params.get('category') ?? '')
  const [categories, setCategories] = useState<string[]>([])
  const [suggestions, setSuggestions] = useState<string[]>([])
  const [suggestOpen, setSuggestOpen] = useState(false)
  const [activeSuggestion, setActiveSuggestion] = useState(-1)

  useEffect(() => {
    getCategories()
      .then((res) => setCategories(res.categories))
      .catch(() => setCategories([]))
  }, [])

  useEffect(() => {
    setQ(params.get('q') ?? '')
    setCategory(params.get('category') ?? '')
    setSuggestOpen(false)
    setActiveSuggestion(-1)
  }, [params])

  useEffect(() => {
    const trimmed = q.trim()
    if (!suggestOpen || !trimmed) return
    let cancelled = false
    const timer = window.setTimeout(() => {
      const query = new URLSearchParams({ q: trimmed, limit: '8' })
      if (category) query.set('category', category)
      searchProducts(query)
        .then((res) => {
          if (cancelled) return
          setSuggestions(suggestionNames(res.items))
          setActiveSuggestion(-1)
        })
        .catch(() => {
          if (!cancelled) setSuggestions([])
        })
    }, 200)
    return () => {
      cancelled = true
      window.clearTimeout(timer)
    }
  }, [q, category, suggestOpen])

  const goShop = (nextCategory: string, query = params.get('q') ?? '') => {
    const next = new URLSearchParams(params)
    const trimmed = query.trim()
    if (trimmed) next.set('q', trimmed)
    else next.delete('q')
    if (nextCategory) next.set('category', nextCategory)
    else next.delete('category')
    next.delete('page')
    navigate(`/?${next.toString()}`)
  }

  const chooseSuggestion = (name: string) => {
    setQ(name)
    setSuggestOpen(false)
    setActiveSuggestion(-1)
    goShop(category, name)
  }

  const onSearch = (e: FormEvent) => {
    e.preventDefault()
    setSuggestOpen(false)
    goShop(category, q)
  }

  const onSearchKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Escape') {
      setSuggestOpen(false)
      setActiveSuggestion(-1)
      return
    }
    if (!suggestOpen || suggestions.length === 0) return
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      setActiveSuggestion((current) => (current + 1) % suggestions.length)
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      setActiveSuggestion((current) => (current <= 0 ? suggestions.length - 1 : current - 1))
    } else if (e.key === 'Enter' && activeSuggestion >= 0) {
      e.preventDefault()
      chooseSuggestion(suggestions[activeSuggestion])
    }
  }

  const activeCategory = params.get('category') ?? ''

  return (
    <div className="app-shell">
      <header className="topbar">
        <div className="topbar-main">
          <Link to="/" className="brand">
            Market<span>Forge</span>
          </Link>
          <form className="search-form" onSubmit={onSearch}>
            <select
              aria-label="Search in"
              value={category}
              onChange={(e) => setCategory(e.target.value)}
            >
              <option value="">All</option>
              {categories.map((name) => (
                <option key={name} value={name}>
                  {name}
                </option>
              ))}
            </select>
            <div className="search-field">
              <input
                value={q}
                onChange={(e) => {
                  const next = e.target.value
                  setQ(next)
                  setActiveSuggestion(-1)
                  if (!next.trim()) {
                    setSuggestions([])
                    setSuggestOpen(false)
                    return
                  }
                  setSuggestOpen(true)
                }}
                onKeyDown={onSearchKeyDown}
                placeholder="Search products, SKU, description"
                aria-label="Search products"
                aria-autocomplete="list"
                aria-expanded={suggestOpen && suggestions.length > 0}
                aria-controls="search-suggestions"
                aria-activedescendant={activeSuggestion >= 0 ? `search-suggestion-${activeSuggestion}` : undefined}
              />
              {suggestOpen && suggestions.length > 0 ? (
                <ul id="search-suggestions" className="search-suggestions" role="listbox">
                  {suggestions.map((name, index) => (
                    <li key={name} role="presentation">
                      <button
                        type="button"
                        id={`search-suggestion-${index}`}
                        role="option"
                        aria-selected={index === activeSuggestion}
                        onMouseDown={(event) => event.preventDefault()}
                        onMouseEnter={() => setActiveSuggestion(index)}
                        onClick={() => chooseSuggestion(name)}
                      >
                        <svg viewBox="0 0 24 24" aria-hidden="true">
                          <circle cx="11" cy="11" r="6.5" fill="none" stroke="currentColor" strokeWidth="2" />
                          <path d="M16 16l5 5" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
                        </svg>
                        <span>{name}</span>
                      </button>
                    </li>
                  ))}
                </ul>
              ) : null}
            </div>
            <button type="submit">Search</button>
          </form>
          <nav className="nav-links">
            {isAdmin ? (
              <NavLink to="/admin/products" className="nav-block">
                <span className="nav-line-small">Store</span>
                <span className="nav-line-strong">Admin</span>
              </NavLink>
            ) : null}
            {user ? (
              <div className="nav-block">
                <span className="nav-line-small">Hello, {user.name}</span>
                <NavLink to="/account" className="nav-line-strong">
                  Account
                </NavLink>
              </div>
            ) : (
              <NavLink to="/login" className="nav-block">
                <span className="nav-line-small">Hello</span>
                <span className="nav-line-strong">Sign in</span>
              </NavLink>
            )}
            <NavLink to="/buys" className="nav-block">
              <span className="nav-line-small">Returns</span>
              <span className="nav-line-strong">& Orders</span>
            </NavLink>
            <Link to="/cart" className="nav-cart" aria-label={`${itemCount} in cart`}>
              <span className="nav-cart-icon" aria-hidden="true">
                <svg className="nav-cart-svg" viewBox="0 0 44 32">
                  <path
                    d="M1 5h7l2.2 18h27l3-13H12"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="1.8"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  />
                  <circle cx="16" cy="28" r="2" fill="currentColor" />
                  <circle cx="33" cy="28" r="2" fill="currentColor" />
                </svg>
                <span className="nav-cart-count">{itemCount}</span>
              </span>
              <span className="nav-cart-label">Cart</span>
            </Link>
          </nav>
        </div>
        <div className="dept-bar">
          <div className="dept-bar-inner">
            <button
              type="button"
              className={activeCategory ? 'dept-all' : 'dept-all active'}
              onClick={() => goShop('')}
            >
              <span className="hamburger" aria-hidden="true" />
              All
            </button>
            <nav className="dept-tabs" aria-label="Departments">
              {categories.map((name) => (
                <button
                  key={name}
                  type="button"
                  className={activeCategory === name ? 'dept-tab active' : 'dept-tab'}
                  onClick={() => goShop(name)}
                >
                  {name}
                </button>
              ))}
            </nav>
          </div>
        </div>
      </header>
      <main className="page">
        <Outlet />
      </main>
      <footer className="footer">
        <p>MarketForge</p>
      </footer>
    </div>
  )
}
