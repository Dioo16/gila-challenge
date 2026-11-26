import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useLocation, useSearchParams } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'
import { apiMock } from '../test/api-mock'
import { product, review, searchResult } from '../test/fixtures'
import '../test/isolate'
import { renderWithProviders } from '../test/render'
import { CatalogPage } from './CatalogPage'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

function SetQuery() {
  const [, setParams] = useSearchParams()
  return (
    <button type="button" onClick={() => setParams({ q: 'lamp' })}>
      Search lamp
    </button>
  )
}

function LocationWatch() {
  const location = useLocation()
  return <p>url:{location.pathname}{location.search}</p>
}

function renderCatalog(path = '/') {
  return renderWithProviders(
    <>
      <CatalogPage />
      <LocationWatch />
    </>,
    path,
  )
}

const listed = product({
  price: 20,
  stock: 2,
  reviews: [review({ rating: 5 }), review({ author: 'Owen', rating: 4, comment: 'Good' })],
})

describe('CatalogPage', () => {
  it('lists products with the review count and asks for 12 per page', async () => {
    apiMock.getCategories.mockResolvedValue({ categories: ['Electronics'] })
    apiMock.searchProducts.mockResolvedValue(searchResult([listed, product({ id: 'p2', name: 'Lamp', stock: 0 })]))
    renderCatalog()
    expect(await screen.findByRole('heading', { name: 'Air Purifier' })).toBeInTheDocument()
    expect(screen.getByText('4.5')).toBeInTheDocument()
    expect(screen.getByText('(2)')).toBeInTheDocument()
    expect(screen.getByText('Only 2 left')).toBeInTheDocument()
    expect(screen.getByText('Out of stock')).toBeInTheDocument()
    expect(screen.getByText('2 products')).toBeInTheDocument()
    const params = apiMock.searchProducts.mock.calls[0][0]
    expect(params.get('limit')).toBe('12')
  })

  it('shows the search heading and an empty catalog', async () => {
    apiMock.searchProducts.mockResolvedValue(searchResult([]))
    renderCatalog('/?q=lamp')
    expect(await screen.findByRole('heading', { name: /lamp/ })).toBeInTheDocument()
    expect(await screen.findByText('No products match your filters.')).toBeInTheDocument()
    expect(apiMock.searchProducts.mock.calls[0][0].get('q')).toBe('lamp')
  })

  it('shows a catalog error', async () => {
    apiMock.searchProducts.mockRejectedValue(new Error('catalog down'))
    renderCatalog()
    expect(await screen.findByText('catalog down')).toBeInTheDocument()
  })

  it('waits while products load', async () => {
    let resolveSearch: (value: ReturnType<typeof searchResult>) => void = () => {}
    apiMock.searchProducts.mockReturnValue(
      new Promise((resolve) => {
        resolveSearch = resolve
      }),
    )
    renderCatalog()
    expect(screen.getByText('Loading products…')).toBeInTheDocument()
    await act(async () => {
      resolveSearch(searchResult([product()]))
    })
    expect(await screen.findByRole('heading', { name: 'Air Purifier' })).toBeInTheDocument()
  })

  it('writes rating, stock, price, category, weight, and page into the url', async () => {
    const user = userEvent.setup({ delay: null })
    apiMock.getCategories.mockResolvedValue({ categories: ['Electronics'] })
    apiMock.searchProducts.mockResolvedValue({ ...searchResult([product()]), total_pages: 3 })
    renderCatalog()
    await screen.findByRole('heading', { name: 'Air Purifier' })

    await user.click(screen.getByRole('radio', { name: /4\.0 out of 5 stars/ }))
    await screen.findByText('url:/?min_rating=4')

    await user.click(screen.getByRole('radio', { name: 'All' }))
    await screen.findByText('url:/')

    await user.click(screen.getByRole('checkbox', { name: 'In stock only' }))
    await screen.findByText('url:/?in_stock=true')

    fireEvent.change(screen.getByRole('spinbutton', { name: 'Min price' }), { target: { value: '10' } })
    await screen.findByText('url:/?in_stock=true&min_price=10')

    await user.selectOptions(screen.getByRole('combobox', { name: 'Category' }), 'Electronics')
    await waitFor(() => expect(screen.getByText(/category=Electronics/)).toBeInTheDocument())

    fireEvent.change(screen.getByLabelText('Maximum weight'), { target: { value: '1' } })
    await waitFor(() => expect(screen.getByText(/max_weight=1\.0/)).toBeInTheDocument())

    await user.click(screen.getByRole('button', { name: 'Next' }))
    await waitFor(() => expect(screen.getByText(/page=2/)).toBeInTheDocument())
    expect(screen.getByRole('button', { name: 'Previous' })).toBeEnabled()
    await user.click(screen.getByRole('button', { name: 'Previous' }))
    await waitFor(() => expect(screen.getByText(/url:\/\?/)).toBeInTheDocument())
  })

  it('keeps the latest search when an older one finishes later', async () => {
    const user = userEvent.setup({ delay: null })
    let resolveFirst: (value: ReturnType<typeof searchResult>) => void = () => {}
    let resolveSecond: (value: ReturnType<typeof searchResult>) => void = () => {}
    apiMock.searchProducts.mockImplementation((params: URLSearchParams) => {
      if (params.get('q') === 'lamp') {
        return new Promise((resolve) => {
          resolveSecond = resolve
        })
      }
      return new Promise((resolve) => {
        resolveFirst = resolve
      })
    })
    renderWithProviders(
      <>
        <CatalogPage />
        <SetQuery />
      </>,
    )
    await user.click(screen.getByRole('button', { name: 'Search lamp' }))
    await act(async () => {
      resolveSecond(searchResult([product({ id: 'p2', name: 'Desk Lamp' })]))
    })
    expect(await screen.findByRole('heading', { name: 'Desk Lamp' })).toBeInTheDocument()
    await act(async () => {
      resolveFirst(searchResult([product({ name: 'Air Purifier' })]))
    })
    expect(screen.getByRole('heading', { name: 'Desk Lamp' })).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: 'Air Purifier' })).not.toBeInTheDocument()
  })

  it('treats a bad page query as page 1', async () => {
    apiMock.searchProducts.mockResolvedValue(searchResult([product()]))
    renderCatalog('/?page=foo')
    expect(await screen.findByText('Page 1 of 1')).toBeInTheDocument()
    expect(apiMock.searchProducts.mock.calls.at(-1)?.[0].get('page')).toBe('1')
  })

  it('keeps an empty category list when that request fails and writes price and weight filters', async () => {
    apiMock.getCategories.mockRejectedValue(new Error('down'))
    apiMock.searchProducts.mockResolvedValue(searchResult([product()]))
    renderCatalog()
    expect(await screen.findByRole('heading', { name: 'Shop products' })).toBeInTheDocument()
    fireEvent.change(screen.getByRole('spinbutton', { name: 'Max price' }), { target: { value: '20' } })
    fireEvent.change(screen.getByRole('slider', { name: 'Minimum weight' }), { target: { value: '5' } })
    fireEvent.change(screen.getByRole('slider', { name: 'Maximum weight' }), { target: { value: '10' } })
    fireEvent.change(screen.getByRole('slider', { name: 'Minimum weight' }), { target: { value: '0' } })
    fireEvent.change(screen.getByRole('slider', { name: 'Maximum weight' }), { target: { value: '40' } })
    await waitFor(() => {
      const params = apiMock.searchProducts.mock.calls.at(-1)?.[0]
      expect(params?.get('max_price')).toBe('20')
      expect(params?.get('min_weight')).toBeNull()
      expect(params?.get('max_weight')).toBeNull()
    })
  })
})
