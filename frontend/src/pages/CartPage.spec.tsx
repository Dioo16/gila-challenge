import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { Route, Routes, useSearchParams } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { apiMock } from '../test/api-mock'
import { order, product, readCart, seedCart } from '../test/fixtures'
import '../test/isolate'
import { renderWithProviders, signInShopper } from '../test/render'
import { useCart } from '../services/cart/cart'
import { CartPage } from './CartPage'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

function Done() {
  const [params] = useSearchParams()
  return <p>done:{params.get('order_id')}</p>
}

function renderCart() {
  return renderWithProviders(
    <Routes>
      <Route path="/cart" element={<CartPage />} />
      <Route path="/checkout/success" element={<Done />} />
      <Route path="/" element={<p>shop</p>} />
    </Routes>,
    '/cart',
  )
}

const heavy = product({ id: 'p1', name: 'Air Purifier', price: 20, stock: 20, weight_kg: 10 })

async function fillAddress(user: ReturnType<typeof userEvent.setup>) {
  await user.type(screen.getByRole('textbox', { name: 'Address' }), '1 Main St')
  await user.type(screen.getByRole('textbox', { name: 'City' }), 'Austin')
  await user.type(screen.getByRole('textbox', { name: 'State' }), 'TX')
  await user.type(screen.getByRole('textbox', { name: 'Postal code' }), '78701')
}

describe('CartPage', () => {
  beforeEach(() => {
    apiMock.getProduct.mockImplementation(async (id: string) => {
      const saved = readCart().find((line) => line.product.id === id)
      if (!saved) throw new Error('missing')
      return saved.product
    })
  })

  it('shows an empty cart', async () => {
    renderCart()
    expect(await screen.findByRole('heading', { name: 'Your cart is empty' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Continue shopping' })).toHaveAttribute('href', '/')
  })

  it('quotes standard and express shipping', async () => {
    const user = userEvent.setup({ delay: null })
    seedCart([{ product: heavy, quantity: 1 }])
    renderCart()
    expect(await screen.findByRole('heading', { name: 'Shopping cart (1)' })).toBeInTheDocument()
    expect(screen.getAllByText('$20.00').length).toBeGreaterThan(0)
    expect(screen.getByText('$8.00')).toBeInTheDocument()
    expect(screen.getByText('$0.64')).toBeInTheDocument()
    expect(screen.getByText('$28.64')).toBeInTheDocument()
    expect(screen.getByText(/Arrives/)).toHaveTextContent('5 business days')
    await user.click(screen.getByRole('radio', { name: '2 business days' }))
    expect(screen.getByText('$24.00')).toBeInTheDocument()
    expect(screen.getByText('$1.92')).toBeInTheDocument()
    expect(screen.getByText('$45.92')).toBeInTheDocument()
    expect(screen.getByText(/Arrives/)).toHaveTextContent('2 business days')
  })

  it('strips a leading zero and removes a line', async () => {
    const user = userEvent.setup({ delay: null })
    seedCart([{ product: heavy, quantity: 1 }])
    renderCart()
    const field = await screen.findByRole('textbox', { name: 'Quantity' })
    await user.clear(field)
    await user.type(field, '010')
    expect(field).toHaveValue('10')
    expect(screen.getByRole('heading', { name: 'Shopping cart (10)' })).toBeInTheDocument()
    await user.clear(field)
    expect(field).toHaveValue('')
    fireEvent.blur(field)
    expect(field).toHaveValue('10')
    await user.type(field, '99')
    expect(field).toHaveValue('20')
    await user.click(screen.getByRole('radio', { name: '2 business days' }))
    await user.click(screen.getByRole('radio', { name: '5 business days' }))
    await user.type(screen.getByRole('textbox', { name: 'Email (optional)' }), 'ada@example.com')
    await user.type(screen.getByRole('textbox', { name: 'Country' }), ' Canada')
    await user.click(screen.getByRole('button', { name: 'Remove' }))
    expect(await screen.findByRole('heading', { name: 'Your cart is empty' })).toBeInTheDocument()
  })

  it('prefills the shopper email', async () => {
    seedCart([{ product: heavy, quantity: 1 }])
    renderCart()
    await signInShopper()
    expect(await screen.findByDisplayValue('ada@example.com')).toBeInTheDocument()
  })

  it('does not send checkout without an address', async () => {
    const user = userEvent.setup({ delay: null })
    seedCart([{ product: heavy, quantity: 1 }])
    renderCart()
    await screen.findByRole('button', { name: 'Place order' })
    await user.click(screen.getByRole('button', { name: 'Place order' }))
    expect(apiMock.checkout).not.toHaveBeenCalled()
  })

  it('clears the cart after a fake payment and keeps it for Stripe', async () => {
    const user = userEvent.setup({ delay: null })
    seedCart([{ product: heavy, quantity: 1 }])
    apiMock.checkout.mockResolvedValue({
      provider: 'fake',
      checkout_url: 'http://localhost/checkout/success?order_id=order-100&provider=fake',
      order: order({ status: 'pending' }),
    })
    renderCart()
    await screen.findByRole('button', { name: 'Place order' })
    await fillAddress(user)
    await user.click(screen.getByRole('button', { name: 'Place order' }))
    expect(await screen.findByText('done:order-100')).toBeInTheDocument()
    expect(readCart()).toEqual([])
    expect(apiMock.checkout).toHaveBeenCalledWith(
      [{ product_id: 'p1', quantity: 1 }],
      '',
      expect.any(String),
      { line1: '1 Main St', city: 'Austin', region: 'TX', postal_code: '78701', country: 'United States' },
      5,
    )

    seedCart([{ product: heavy, quantity: 1 }])
    apiMock.getPaymentConfig.mockResolvedValue({ provider: 'stripe' })
    apiMock.checkout.mockResolvedValue({
      provider: 'stripe',
      checkout_url: 'https://checkout.stripe.com/c/pay/cs_test',
      order: order({ status: 'pending' }),
    })
    renderCart()
    await screen.findByRole('button', { name: 'Pay with Stripe' })
    await fillAddress(user)
    await user.click(screen.getByRole('button', { name: 'Pay with Stripe' }))
    expect(readCart()).toHaveLength(1)
  })

  it('replaces a stored price and drops a product that is gone or out of stock', async () => {
    seedCart([
      { product: heavy, quantity: 4 },
      { product: product({ id: 'p2', name: 'Old Lamp', price: 5, stock: 2 }), quantity: 1 },
    ])
    apiMock.getProduct.mockImplementation(async (id: string) => {
      if (id === 'p1') return product({ ...heavy, price: 30, stock: 2 })
      throw new Error('missing')
    })
    renderCart()
    expect(await screen.findByRole('heading', { name: 'Shopping cart (2)' })).toBeInTheDocument()
    await waitFor(() => expect(screen.getAllByText('$60.00').length).toBeGreaterThan(0))
    expect(screen.queryByText('Old Lamp')).not.toBeInTheDocument()
    expect(readCart()).toHaveLength(1)
  })

  it('shows a checkout error', async () => {
    const user = userEvent.setup({ delay: null })
    seedCart([{ product: heavy, quantity: 1 }])
    apiMock.checkout.mockRejectedValue(new Error('a complete delivery address is required'))
    renderCart()
    await screen.findByRole('button', { name: 'Place order' })
    await fillAddress(user)
    await user.click(screen.getByRole('button', { name: 'Place order' }))
    expect(await screen.findByText('a complete delivery address is required')).toBeInTheDocument()
    expect(screen.getByText('Payment provider: fake')).toBeInTheDocument()
  })

  it('uses a generic checkout failure when the rejection is not an error', async () => {
    const user = userEvent.setup({ delay: null })
    seedCart([{ product: heavy, quantity: 1 }])
    apiMock.checkout.mockRejectedValue('nope')
    renderCart()
    await screen.findByRole('button', { name: 'Place order' })
    await fillAddress(user)
    await user.click(screen.getByRole('button', { name: 'Place order' }))
    expect(await screen.findByText('Checkout failed')).toBeInTheDocument()
  })

  it('uses the fake provider when config fails and leaves the site when checkout has no redirect', async () => {
    const user = userEvent.setup({ delay: null })
    seedCart([{ product: heavy, quantity: 1 }])
    apiMock.getProduct.mockResolvedValue(heavy)
    apiMock.getPaymentConfig.mockRejectedValue(new Error('down'))
    apiMock.checkout.mockResolvedValue({ provider: 'fake', order: order({ id: 'order-100' }) })
    renderCart()
    expect(await screen.findByText('Payment provider: fake')).toBeInTheDocument()
    await fillAddress(user)
    await user.click(screen.getByRole('button', { name: 'Place order' }))
    expect(await screen.findByText('done:order-100')).toBeInTheDocument()
    expect(readCart()).toEqual([])
  })

  it('drops a product refresh that finishes after the cart unmounts', async () => {
    let resolveProduct: (value: ReturnType<typeof product>) => void = () => {}
    apiMock.getProduct.mockReturnValue(
      new Promise((resolve) => {
        resolveProduct = resolve
      }),
    )
    seedCart([{ product: heavy, quantity: 1 }])
    const view = renderCart()
    expect(await screen.findByRole('heading', { name: 'Shopping cart (1)' })).toBeInTheDocument()
    view.unmount()
    await act(async () => {
      resolveProduct(heavy)
    })
  })

  it('keeps a line that was added while the cart was refreshing', async () => {
    const user = userEvent.setup({ delay: null })
    let resolveProduct: (value: ReturnType<typeof product>) => void = () => {}
    apiMock.getProduct.mockReturnValue(
      new Promise((resolve) => {
        resolveProduct = resolve
      }),
    )
    seedCart([{ product: heavy, quantity: 1 }])
    function Extra() {
      const cart = useCart()
      return (
        <button
          type="button"
          onClick={() => cart.addItem(product({ id: 'p9', name: 'Lamp', price: 3, stock: 4 }), 1)}
        >
          add lamp
        </button>
      )
    }
    renderWithProviders(
      <Routes>
        <Route
          path="/cart"
          element={
            <>
              <CartPage />
              <Extra />
            </>
          }
        />
      </Routes>,
      '/cart',
    )
    expect(await screen.findByRole('heading', { name: 'Shopping cart (1)' })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'add lamp' }))
    await act(async () => {
      resolveProduct({ ...heavy, price: 30 })
    })
    expect(await screen.findByText('Lamp')).toBeInTheDocument()
  })
})
