import { act, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { Link, Route, Routes } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'
import { apiMock } from '../test/api-mock'
import { product, review } from '../test/fixtures'
import '../test/isolate'
import { renderWithProviders } from '../test/render'
import { CartPage } from './CartPage'
import { ProductPage } from './ProductPage'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

function renderProduct() {
  return renderWithProviders(
    <Routes>
      <Route path="/products/:id" element={<ProductPage />} />
      <Route path="/cart" element={<CartPage />} />
    </Routes>,
    '/products/p1',
  )
}

describe('ProductPage', () => {
  it('shows the product, reviews, and a way into the cart', async () => {
    const user = userEvent.setup({ delay: null })
    apiMock.getProduct.mockResolvedValue(
      product({
        reviews: [review(), review({ author: 'Owen Blake', rating: 4, comment: 'Good' })],
      }),
    )
    renderProduct()
    expect(screen.getByText('Loading product…')).toBeInTheDocument()
    expect(await screen.findByRole('heading', { name: 'Air Purifier' })).toBeInTheDocument()
    expect(screen.getByText('$189.99')).toBeInTheDocument()
    expect(screen.getByText('16 in stock')).toBeInTheDocument()
    expect(screen.getByText('HEPA air purifier')).toBeInTheDocument()
    expect(screen.getByText('AP-002')).toBeInTheDocument()
    expect(screen.getByText('5.2 kg')).toBeInTheDocument()
    expect(screen.getByText('2 ratings')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Nora Berg' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Go to cart' })).toHaveAttribute('href', '/cart')
    await user.click(screen.getByRole('link', { name: 'Go to cart' }))
    expect(await screen.findByRole('heading', { name: 'Your cart is empty' })).toBeInTheDocument()
  })

  it('drops a leading zero and adds the typed quantity', async () => {
    const user = userEvent.setup({ delay: null })
    apiMock.getProduct.mockResolvedValue(product({ price: 20, stock: 16, weight_kg: 0 }))
    renderProduct()
    const field = await screen.findByRole('textbox', { name: 'Quantity' })
    await user.clear(field)
    await user.type(field, '010')
    expect(field).toHaveValue('10')
    await user.click(screen.getByRole('button', { name: 'Add to cart' }))
    await user.click(screen.getByRole('link', { name: 'Go to cart' }))
    expect(await screen.findByRole('heading', { name: 'Shopping cart (10)' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Air Purifier' })).toBeInTheDocument()
  })

  it('describes low stock and an unavailable product', async () => {
    apiMock.getProduct.mockResolvedValue(product({ stock: 2 }))
    const view = renderProduct()
    expect(await screen.findByText('Only 2 left in stock — order soon')).toBeInTheDocument()
    apiMock.getProduct.mockResolvedValue(product({ id: 'p2', stock: 0 }))
    view.unmount()
    renderWithProviders(
      <Routes>
        <Route path="/products/:id" element={<ProductPage />} />
      </Routes>,
      '/products/p2',
    )
    expect(await screen.findByText('Currently unavailable')).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Quantity' })).toBeDisabled()
  })

  it('shows an error from the product request', async () => {
    apiMock.getProduct.mockRejectedValue(new Error('missing'))
    renderProduct()
    expect(await screen.findByText('missing')).toBeInTheDocument()
  })

  it('does not keep the previous product when the id changes', async () => {
    const user = userEvent.setup({ delay: null })
    let resolveFirst: (value: ReturnType<typeof product>) => void = () => {}
    let resolveSecond: (value: ReturnType<typeof product>) => void = () => {}
    apiMock.getProduct.mockImplementation((id: string) => {
      if (id === 'p1') {
        return new Promise((resolve) => {
          resolveFirst = resolve
        })
      }
      return new Promise((resolve) => {
        resolveSecond = resolve
      })
    })
    renderWithProviders(
      <>
        <Link to="/products/p2">Open lamp</Link>
        <Routes>
          <Route path="/products/:id" element={<ProductPage />} />
        </Routes>
      </>,
      '/products/p1',
    )
    await act(async () => {
      resolveFirst(product({ name: 'Air Purifier' }))
    })
    expect(await screen.findByRole('heading', { name: 'Air Purifier' })).toBeInTheDocument()
    await user.click(screen.getByRole('link', { name: 'Open lamp' }))
    expect(screen.getByText('Loading product…')).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: 'Air Purifier' })).not.toBeInTheDocument()
    await act(async () => {
      resolveFirst(product({ name: 'Air Purifier' }))
      resolveSecond(product({ id: 'p2', name: 'Desk Lamp' }))
    })
    expect(await screen.findByRole('heading', { name: 'Desk Lamp' })).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: 'Air Purifier' })).not.toBeInTheDocument()
  })

  it('keeps the loading state until the product arrives', async () => {
    let resolveProduct: (value: ReturnType<typeof product>) => void = () => {}
    apiMock.getProduct.mockReturnValue(
      new Promise((resolve) => {
        resolveProduct = resolve
      }),
    )
    renderProduct()
    expect(screen.getByText('Loading product…')).toBeInTheDocument()
    await act(async () => {
      resolveProduct(product())
    })
    expect(await screen.findByRole('heading', { name: 'Air Purifier' })).toBeInTheDocument()
  })

  it('stays on the loading state when the route has no product id', () => {
    renderWithProviders(
      <Routes>
        <Route path="/products" element={<ProductPage />} />
      </Routes>,
      '/products',
    )
    expect(screen.getByText('Loading product…')).toBeInTheDocument()
    expect(apiMock.getProduct).not.toHaveBeenCalled()
  })

  it('renders a product that has no review list', async () => {
    apiMock.getProduct.mockResolvedValue(product({ reviews: undefined, stock: 16 }))
    renderProduct()
    expect(await screen.findByRole('heading', { name: 'Air Purifier' })).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: 'Reviews' })).not.toBeInTheDocument()
  })
})
