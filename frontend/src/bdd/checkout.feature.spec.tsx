import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describeFeature, loadFeature } from '@amiceli/vitest-cucumber'
import { Route, Routes, useSearchParams } from 'react-router-dom'
import { expect, vi } from 'vitest'
import { CartPage } from '../pages/CartPage'
import { CheckoutCancelPage, CheckoutSuccessPage } from '../pages/CheckoutResultPage'
import { apiMock } from '../test/api-mock'
import { featurePath, finishScenarios } from '../test/feature'
import { order, product, readCart, seedCart } from '../test/fixtures'
import { resetBrowser } from '../test/reset'
import { renderWithProviders } from '../test/render'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

const feature = await loadFeature(featurePath(import.meta.url, 'checkout.feature'))
const item = product({ price: 20, stock: 5, weight_kg: 0 })

function Done() {
  const [params] = useSearchParams()
  return <p>done:{params.get('order_id')}</p>
}

function renderCart() {
  seedCart([{ product: item, quantity: 1 }])
  return renderWithProviders(
    <Routes>
      <Route path="/cart" element={<CartPage />} />
      <Route path="/checkout/success" element={<Done />} />
    </Routes>,
    '/cart',
  )
}

async function fillAddress(shopper: ReturnType<typeof userEvent.setup>) {
  await shopper.type(screen.getByRole('textbox', { name: 'Address' }), '1 Main St')
  await shopper.type(screen.getByRole('textbox', { name: 'City' }), 'Austin')
  await shopper.type(screen.getByRole('textbox', { name: 'Postal code' }), '78701')
}

describeFeature(feature, ({ Scenario, BeforeEachScenario, AfterEachScenario }) => {
  BeforeEachScenario(() => {
    resetBrowser()
    apiMock.getProduct.mockImplementation(async (id: string) => {
      const saved = readCart().find((line) => line.product.id === id)
      if (!saved) throw new Error('missing')
      return saved.product
    })
  })
  finishScenarios(AfterEachScenario)
  let shopper = userEvent.setup({ delay: null })

  Scenario('Checkout requires a delivery address', ({ Given, When, Then }) => {
    Given('the cart has one product ready to buy', async () => {
      renderCart()
      expect(await screen.findByRole('button', { name: 'Place order' })).toBeInTheDocument()
    })
    When('they place the order without an address', async () => {
      shopper = userEvent.setup({ delay: null })
      await shopper.click(screen.getByRole('button', { name: 'Place order' }))
    })
    Then('the order is not sent', () => {
      expect(apiMock.checkout).not.toHaveBeenCalled()
    })
  })

  Scenario('A fake payment clears the cart', ({ Given, When, Then, And }) => {
    Given('the cart has one product ready to buy', async () => {
      renderCart()
      expect(await screen.findByRole('button', { name: 'Place order' })).toBeInTheDocument()
    })
    When('they enter a delivery address and place the order', async () => {
      apiMock.checkout.mockResolvedValue({
        provider: 'fake',
        checkout_url: 'http://localhost/checkout/success?order_id=order-100&provider=fake',
        order: order({ status: 'pending' }),
      })
      shopper = userEvent.setup({ delay: null })
      await fillAddress(shopper)
      await shopper.click(screen.getByRole('button', { name: 'Place order' }))
    })
    Then('the cart is cleared', async () => {
      expect(await screen.findByText('done:order-100')).toBeInTheDocument()
      expect(readCart()).toEqual([])
    })
    And('they see the order confirmation', () => {
      expect(screen.getByText('done:order-100')).toBeInTheDocument()
    })
  })

  Scenario('Stripe keeps the cart until payment', ({ Given, And, When, Then }) => {
    Given('Stripe is the payment provider', () => {
      apiMock.getPaymentConfig.mockResolvedValue({ provider: 'stripe' })
    })
    And('the cart has one product ready to buy', async () => {
      renderCart()
      expect(await screen.findByRole('button', { name: 'Pay with Stripe' })).toBeInTheDocument()
    })
    When('they enter a delivery address and pay', async () => {
      apiMock.checkout.mockResolvedValue({
        provider: 'stripe',
        checkout_url: 'https://checkout.stripe.com/c/pay/cs_test',
        order: order({ status: 'pending' }),
      })
      shopper = userEvent.setup({ delay: null })
      await fillAddress(shopper)
      await shopper.click(screen.getByRole('button', { name: 'Pay with Stripe' }))
    })
    Then('the cart still has the product', () => {
      expect(readCart()).toHaveLength(1)
    })
  })

  Scenario('A paid order clears the cart on return', ({ Given, When, Then }) => {
    Given('a paid order is waiting to be confirmed', () => {
      seedCart([{ product: item, quantity: 1 }])
      apiMock.confirmOrder.mockResolvedValue(order({ status: 'paid' }))
    })
    When('the shopper returns from checkout', () => {
      renderWithProviders(
        <Routes>
          <Route path="/checkout/success" element={<CheckoutSuccessPage />} />
        </Routes>,
        '/checkout/success?order_id=order-100',
      )
    })
    Then('the cart is empty', async () => {
      expect(await screen.findByRole('heading', { name: 'Thank you' })).toBeInTheDocument()
      expect(readCart()).toEqual([])
    })
  })

  Scenario('Cancelling checkout releases the order', ({ Given, When, Then }) => {
    Given('a checkout was cancelled', () => {
      apiMock.cancelOrder.mockResolvedValue(order({ status: 'cancelled' }))
    })
    When('the shopper returns to the cancel page', () => {
      renderWithProviders(
        <Routes>
          <Route path="/checkout/cancel" element={<CheckoutCancelPage />} />
        </Routes>,
        '/checkout/cancel?order_id=order-100',
      )
    })
    Then('the order is marked cancelled', async () => {
      expect(await screen.findByText('Order order-100 marked as cancelled.')).toBeInTheDocument()
    })
  })
})
