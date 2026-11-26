import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { describe, expect, it } from 'vitest'
import { CartProvider } from '../services/cart/cart'
import { product, review } from '../test/fixtures'
import '../test/isolate'
import { ProductCard } from './ProductCard'

function renderCard(item = product()) {
  return render(
    <CartProvider>
      <MemoryRouter>
        <ProductCard product={item} />
      </MemoryRouter>
    </CartProvider>,
  )
}

describe('ProductCard', () => {
  it('links to the product and shows the price, rating, and review count', () => {
    renderCard(
      product({
        price: 20,
        reviews: [review({ rating: 5 }), review({ author: 'Owen Blake', rating: 4, comment: 'Good' })],
      }),
    )
    const links = screen.getAllByRole('link', { name: 'Air Purifier' })
    expect(links).toHaveLength(2)
    for (const link of links) expect(link).toHaveAttribute('href', '/products/p1')
    expect(screen.getByText('$20.00')).toBeInTheDocument()
    expect(screen.getByText('4.5')).toBeInTheDocument()
    expect(screen.getByText('(2)')).toBeInTheDocument()
    expect(screen.getByText('In stock')).toBeInTheDocument()
  })

  it('describes low stock and an empty shelf', () => {
    const { rerender } = renderCard(product({ stock: 2 }))
    expect(screen.getByText('Only 2 left')).toBeInTheDocument()
    rerender(
      <CartProvider>
        <MemoryRouter>
          <ProductCard product={product({ stock: 0 })} />
        </MemoryRouter>
      </CartProvider>,
    )
    expect(screen.getByText('Out of stock')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Add to cart' })).toBeDisabled()
  })

  it('renders a script-like name as text', () => {
    const { container } = renderCard(product({ name: "<script>alert('xss')</script>" }))
    expect(screen.getByRole('heading', { name: "alert('xss')" })).toBeInTheDocument()
    expect(container.querySelector('script')).toBeNull()
  })

  it('hides the rating when the product has no reviews', () => {
    renderCard(product({ reviews: [] }))
    expect(screen.queryByText(/\(\d+\)/)).not.toBeInTheDocument()
  })

  it('uses a placeholder when the category is empty and reviews are missing', () => {
    renderCard(product({ category: '', reviews: undefined }))
    expect(screen.getByText('?')).toBeInTheDocument()
  })
})
