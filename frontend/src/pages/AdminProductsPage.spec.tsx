import { fireEvent, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { apiMock } from '../test/api-mock'
import { product, searchResult } from '../test/fixtures'
import '../test/isolate'
import { renderWithProviders } from '../test/render'
import { AdminProductsPage } from './AdminProductsPage'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

const lamp = product({ id: 'lamp', sku: 'DL-1', name: 'Desk Lamp', price: 12.5, stock: 4 })

describe('AdminProductsPage', () => {
  it('creates, edits, and deletes a product', async () => {
    const user = userEvent.setup({ delay: null })
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    apiMock.searchProducts
      .mockResolvedValueOnce(searchResult([]))
      .mockResolvedValueOnce(searchResult([lamp]))
      .mockResolvedValue(searchResult([lamp]))
    apiMock.createProduct.mockResolvedValue(lamp)
    apiMock.updateProduct.mockResolvedValue(lamp)
    apiMock.deleteProduct.mockResolvedValue(undefined)
    renderWithProviders(<AdminProductsPage />)
    expect(await screen.findByRole('heading', { name: 'Product admin' })).toBeInTheDocument()
    expect(screen.getByText('./scripts/import_csv.sh')).toBeInTheDocument()

    await user.type(screen.getByRole('textbox', { name: 'SKU' }), 'DL-1')
    await user.type(screen.getByRole('textbox', { name: 'Name' }), 'Desk Lamp')
    await user.type(screen.getByRole('textbox', { name: 'Category' }), 'Home')
    await user.type(screen.getByRole('textbox', { name: 'Description' }), 'Bright')
    fireEvent.change(screen.getByRole('spinbutton', { name: 'Weight (kg)' }), { target: { value: '1.2' } })
    fireEvent.change(screen.getByRole('spinbutton', { name: 'Price' }), { target: { value: '12.5' } })
    fireEvent.change(screen.getByRole('spinbutton', { name: 'Stock' }), { target: { value: '4' } })
    await user.click(screen.getByRole('button', { name: 'Create' }))
    expect(apiMock.createProduct).toHaveBeenCalledWith({
      sku: 'DL-1',
      name: 'Desk Lamp',
      description: 'Bright',
      category: 'Home',
      price: 12.5,
      stock: 4,
      weight_kg: 1.2,
    })
    expect(await screen.findByText('Product created')).toBeInTheDocument()
    expect(await screen.findByText('Desk Lamp')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Edit' }))
    expect(screen.getByRole('heading', { name: 'Edit product' })).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'SKU' })).toHaveValue('DL-1')
    await user.clear(screen.getByRole('textbox', { name: 'Name' }))
    await user.type(screen.getByRole('textbox', { name: 'Name' }), 'Bright Lamp')
    await user.click(screen.getByRole('button', { name: 'Save changes' }))
    expect(apiMock.updateProduct).toHaveBeenCalledWith('lamp', expect.objectContaining({ name: 'Bright Lamp' }))
    expect(await screen.findByText('Product updated')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Edit' }))
    await user.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(screen.getByRole('heading', { name: 'Create product' })).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Delete' }))
    expect(apiMock.deleteProduct).toHaveBeenCalledWith('lamp')
    expect(await screen.findByText('Product deleted')).toBeInTheDocument()
  })

  it('does not create an empty product or delete without confirmation', async () => {
    const user = userEvent.setup({ delay: null })
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(false)
    apiMock.searchProducts.mockResolvedValue(searchResult([lamp]))
    renderWithProviders(<AdminProductsPage />)
    await screen.findByRole('button', { name: 'Create' })
    await user.click(screen.getByRole('button', { name: 'Create' }))
    expect(apiMock.createProduct).not.toHaveBeenCalled()
    await user.click(await screen.findByRole('button', { name: 'Delete' }))
    expect(confirm).toHaveBeenCalledWith('Delete this product?')
    expect(apiMock.deleteProduct).not.toHaveBeenCalled()
  })

  it('shows an unsafe product name as text', async () => {
    apiMock.searchProducts.mockResolvedValue(
      searchResult([product({ name: "<script>alert('xss')</script>" })]),
    )
    const { container } = renderWithProviders(<AdminProductsPage />)
    expect(await screen.findByText("alert('xss')")).toBeInTheDocument()
    expect(container.querySelector('script')).toBeNull()
  })

  it('filters the catalog and shows a save error', async () => {
    const user = userEvent.setup({ delay: null })
    apiMock.searchProducts.mockResolvedValue(searchResult([]))
    apiMock.createProduct.mockRejectedValue(new Error('sku exists'))
    renderWithProviders(<AdminProductsPage />)
    await screen.findByRole('heading', { name: 'Catalog' })
    await user.type(screen.getByPlaceholderText('Filter products'), 'lamp')
    await user.keyboard('{Enter}')
    expect(apiMock.searchProducts).toHaveBeenCalledWith(expect.any(URLSearchParams))
    const last = apiMock.searchProducts.mock.calls.at(-1)?.[0]
    expect(last?.get('q')).toBe('lamp')

    await user.type(screen.getByRole('textbox', { name: 'SKU' }), 'DL-1')
    await user.type(screen.getByRole('textbox', { name: 'Name' }), 'Desk Lamp')
    await user.click(screen.getByRole('button', { name: 'Create' }))
    expect(await screen.findByText('sku exists')).toBeInTheDocument()
  })

  it('uses a generic message when delete fails without an error', async () => {
    const user = userEvent.setup({ delay: null })
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    apiMock.searchProducts.mockResolvedValue(searchResult([lamp]))
    apiMock.deleteProduct.mockRejectedValue('nope')
    renderWithProviders(<AdminProductsPage />)
    await user.click(await screen.findByRole('button', { name: 'Delete' }))
    expect(await screen.findByText('Delete failed')).toBeInTheDocument()
  })

  it('uses a generic save failure and the delete error message', async () => {
    const user = userEvent.setup({ delay: null })
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    apiMock.searchProducts.mockResolvedValue(searchResult([lamp]))
    apiMock.createProduct.mockRejectedValue('nope')
    apiMock.deleteProduct.mockRejectedValue(new Error('gone'))
    renderWithProviders(<AdminProductsPage />)
    await user.type(await screen.findByRole('textbox', { name: 'SKU' }), 'DL-1')
    await user.type(screen.getByRole('textbox', { name: 'Name' }), 'Desk Lamp')
    await user.click(screen.getByRole('button', { name: 'Create' }))
    expect(await screen.findByText('Save failed')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Delete' }))
    expect(await screen.findByText('gone')).toBeInTheDocument()
  })

  it('shows a catalog failure from the first load and from the filter', async () => {
    const user = userEvent.setup({ delay: null })
    apiMock.searchProducts
      .mockRejectedValueOnce(new Error('catalog down'))
      .mockRejectedValueOnce(new Error('filter down'))
    renderWithProviders(<AdminProductsPage />)
    expect(await screen.findByText('catalog down')).toBeInTheDocument()
    await user.type(screen.getByPlaceholderText('Filter products'), 'lamp')
    await user.keyboard('{Enter}')
    expect(await screen.findByText('filter down')).toBeInTheDocument()
  })
})
