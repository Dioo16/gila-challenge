import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes, useSearchParams } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'
import { AuthProvider } from '../services/auth/auth'
import { CartProvider } from '../services/cart/cart'
import { apiMock } from '../test/api-mock'
import { product, searchResult, seedCart, user } from '../test/fixtures'
import '../test/isolate'
import { signInShopper } from '../test/render'
import { Layout } from './Layout'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

function SearchProbe() {
  const [params] = useSearchParams()
  return <p>filters:[{params.toString()}]</p>
}

function renderLayout(path = '/') {
  return render(
    <AuthProvider>
      <CartProvider>
        <MemoryRouter initialEntries={[path]}>
          <Routes>
            <Route element={<Layout />}>
              <Route path="/" element={<SearchProbe />} />
            </Route>
          </Routes>
        </MemoryRouter>
      </CartProvider>
    </AuthProvider>,
  )
}

describe('Layout', () => {
  it('shows a guest the sign-in link, orders, and a cart count of zero', async () => {
    renderLayout()
    expect(await screen.findByRole('link', { name: /sign in/i })).toHaveAttribute('href', '/login')
    expect(screen.getByRole('link', { name: /returns/i })).toHaveAttribute('href', '/buys')
    expect(screen.getByRole('link', { name: '0 in cart' })).toHaveAttribute('href', '/cart')
    expect(screen.queryByRole('link', { name: 'Store Admin' })).not.toBeInTheDocument()
  })

  it('shows the shopper name, account, admin link, and the cart count', async () => {
    apiMock.me.mockResolvedValue(user({ role: 'admin', name: 'Ada' }))
    seedCart([{ product: product(), quantity: 2 }, { product: product({ id: 'p2' }), quantity: 1 }])
    renderLayout()
    await signInShopper()
    expect(await screen.findByText('Hello, Ada')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Account' })).toHaveAttribute('href', '/account')
    expect(screen.getByRole('link', { name: 'StoreAdmin' })).toHaveAttribute('href', '/admin/products')
    expect(screen.getByRole('link', { name: '3 in cart' })).toBeInTheDocument()
  })

  it('searches from the header and filters by a department', async () => {
    const userEvents = userEvent.setup({ delay: null })
    apiMock.getCategories.mockResolvedValue({ categories: ['Books', 'Electronics'] })
    renderLayout()
    expect(await screen.findByRole('button', { name: 'Electronics' })).toBeInTheDocument()
    await userEvents.selectOptions(screen.getByRole('combobox', { name: 'Search in' }), 'Books')
    await userEvents.type(screen.getByRole('textbox', { name: 'Search products' }), 'desk')
    await userEvents.click(screen.getByRole('button', { name: 'Search' }))
    expect(await screen.findByText('filters:[q=desk&category=Books]')).toBeInTheDocument()
    await userEvents.click(screen.getByRole('button', { name: 'Electronics' }))
    expect(await screen.findByText('filters:[q=desk&category=Electronics]')).toBeInTheDocument()
    await userEvents.click(screen.getByRole('button', { name: 'All' }))
    expect(await screen.findByText('filters:[q=desk]')).toBeInTheDocument()
  })

  it('suggests product names while typing and searches the chosen one', async () => {
    const userEvents = userEvent.setup({ delay: null })
    apiMock.searchProducts.mockResolvedValue(
      searchResult([
        product({ name: 'Wifi Camera' }),
        product({ id: 'p2', name: 'Wifi Speaker' }),
        product({ id: 'p3', name: 'Wifi Speaker' }),
      ]),
    )
    renderLayout()
    await userEvents.type(screen.getByRole('textbox', { name: 'Search products' }), 'wifi')
    expect(await screen.findByRole('option', { name: 'Wifi Camera' })).toBeInTheDocument()
    expect(screen.getAllByRole('option', { name: 'Wifi Speaker' })).toHaveLength(1)
    await userEvents.click(screen.getByRole('option', { name: 'Wifi Camera' }))
    expect(await screen.findByText('filters:[q=Wifi+Camera]')).toBeInTheDocument()
    expect(screen.queryByRole('option', { name: 'Wifi Camera' })).not.toBeInTheDocument()
  })

  it('keeps the latest suggestions when an older search finishes later', async () => {
    const userEvents = userEvent.setup({ delay: null })
    const pending: Array<{ q: string | null; resolve: (value: ReturnType<typeof searchResult>) => void }> = []
    apiMock.searchProducts.mockImplementation(
      (params: URLSearchParams) =>
        new Promise((resolve) => {
          pending.push({ q: params.get('q'), resolve })
        }),
    )
    renderLayout()
    const input = screen.getByRole('textbox', { name: 'Search products' })
    await userEvents.type(input, 'w')
    await vi.waitFor(() => expect(pending.some((item) => item.q === 'w')).toBe(true))
    await userEvents.type(input, 'i')
    await vi.waitFor(() => expect(pending.some((item) => item.q === 'wi')).toBe(true))
    pending.find((item) => item.q === 'wi')?.resolve(searchResult([product({ name: 'Wifi Camera' })]))
    pending.find((item) => item.q === 'w')?.resolve(searchResult([product({ name: 'Air Purifier' })]))
    expect(await screen.findByRole('option', { name: 'Wifi Camera' })).toBeInTheDocument()
    expect(screen.queryByRole('option', { name: 'Air Purifier' })).not.toBeInTheDocument()
  })

  it('keeps the active catalog filters when the header searches', async () => {
    const userEvents = userEvent.setup({ delay: null })
    apiMock.getCategories.mockResolvedValue({ categories: ['Books'] })
    renderLayout('/?min_rating=4&in_stock=true&page=2')
    await userEvents.type(screen.getByRole('textbox', { name: 'Search products' }), 'lamp')
    await userEvents.click(screen.getByRole('button', { name: 'Search' }))
    const filters = await screen.findByText(/filters:\[/)
    expect(filters).toHaveTextContent('min_rating=4')
    expect(filters).toHaveTextContent('in_stock=true')
    expect(filters).toHaveTextContent('q=lamp')
    expect(filters.textContent).not.toContain('page=')
  })

  it('moves through suggestions with the keyboard and clears them when the query is empty', async () => {
    const userEvents = userEvent.setup({ delay: null })
    apiMock.getCategories.mockResolvedValue({ categories: ['Home'] })
    apiMock.searchProducts.mockResolvedValue(
      searchResult([
        product({ name: 'Wifi Camera' }),
        product({ id: 'p2', name: 'wifi camera' }),
        product({ id: 'p3', name: '   ' }),
        product({ id: 'p4', name: 'Wifi Speaker' }),
      ]),
    )
    renderLayout()
    expect(await screen.findByRole('option', { name: 'Home' })).toBeInTheDocument()
    await userEvents.selectOptions(screen.getByRole('combobox', { name: 'Search in' }), 'Home')
    const input = screen.getByRole('textbox', { name: 'Search products' })
    await userEvents.type(input, 'wifi')
    expect(await screen.findByRole('option', { name: 'Wifi Camera' })).toBeInTheDocument()
    expect(screen.getAllByRole('option', { name: /Wifi/i })).toHaveLength(2)
    await userEvents.keyboard('{ArrowUp}')
    await userEvents.hover(screen.getByRole('option', { name: 'Wifi Speaker' }))
    await userEvents.keyboard('{ArrowDown}{Enter}')
    expect(await screen.findByText(/q=Wifi\+Camera/)).toBeInTheDocument()
    await userEvents.clear(input)
    expect(screen.queryByRole('option', { name: 'Wifi Camera' })).not.toBeInTheDocument()
    await userEvents.keyboard('{Escape}{ArrowDown}')
  })

  it('clears a search and survives a category failure', async () => {
    const userEvents = userEvent.setup({ delay: null })
    apiMock.getCategories.mockRejectedValue(new Error('down'))
    renderLayout('/?q=lamp')
    const input = await screen.findByRole('textbox', { name: 'Search products' })
    expect(input).toHaveValue('lamp')
    await userEvents.clear(input)
    await userEvents.click(screen.getByRole('button', { name: 'Search' }))
    expect(await screen.findByText('filters:[]')).toBeInTheDocument()
  })

  it('hides suggestions when the search request fails', async () => {
    const userEvents = userEvent.setup({ delay: null })
    apiMock.searchProducts.mockRejectedValue(new Error('down'))
    renderLayout()
    await userEvents.type(screen.getByRole('textbox', { name: 'Search products' }), 'wifi')
    await vi.waitFor(() => expect(apiMock.searchProducts).toHaveBeenCalled())
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })
})
