import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describeFeature, loadFeature } from '@amiceli/vitest-cucumber'
import { expect, vi } from 'vitest'
import { Route, Routes } from 'react-router-dom'
import App from '../App'
import { CartPage } from '../pages/CartPage'
import { featurePath, finishScenarios } from '../test/feature'
import { apiMock } from '../test/api-mock'
import { product, readCart, seedCart } from '../test/fixtures'
import { resetBrowser } from '../test/reset'
import { renderWithProviders, signInShopper } from '../test/render'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

const feature = await loadFeature(featurePath(import.meta.url, 'cart.feature'))
const heavy = product({ price: 20, stock: 20, weight_kg: 10 })

function renderCart() {
  return renderWithProviders(
    <Routes>
      <Route path="/cart" element={<CartPage />} />
    </Routes>,
    '/cart',
  )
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

  Scenario('An empty cart sends the shopper back to the catalog', ({ Given, When, Then, And }) => {
    Given('a signed-in shopper with an empty cart', async () => {
      window.history.pushState({}, '', '/')
      render(<App />)
      await signInShopper()
      expect(await screen.findByRole('link', { name: 'Account' })).toBeInTheDocument()
    })
    When('they open the cart', async () => {
      shopper = userEvent.setup({ delay: null })
      await shopper.click(screen.getByRole('link', { name: '0 in cart' }))
    })
    Then('they see an empty cart', async () => {
      expect(await screen.findByRole('heading', { name: 'Your cart is empty' })).toBeInTheDocument()
    })
    And('they can continue shopping', () => {
      expect(screen.getByRole('link', { name: 'Continue shopping' })).toHaveAttribute('href', '/')
    })
  })

  Scenario('Standard shipping is added for a 10 kg product', ({ Given, When, Then, And }) => {
    Given('the cart has one 10 kg product priced 20 dollars', async () => {
      seedCart([{ product: heavy, quantity: 1 }])
      renderCart()
      expect(await screen.findByRole('heading', { name: 'Shopping cart (1)' })).toBeInTheDocument()
    })
    When('they view the cart summary', () => {
      expect(screen.getByRole('heading', { name: 'Order summary' })).toBeInTheDocument()
    })
    Then('the shipping cost is "$8.00"', () => {
      expect(screen.getByText('$8.00')).toBeInTheDocument()
    })
    And('the shipping tax is "$0.64"', () => {
      expect(screen.getByText('$0.64')).toBeInTheDocument()
    })
    And('the total is "$28.64"', () => {
      expect(screen.getByText('$28.64')).toBeInTheDocument()
    })
  })

  Scenario('Express shipping costs more', ({ Given, When, Then, And }) => {
    Given('the cart has one 10 kg product priced 20 dollars', async () => {
      seedCart([{ product: heavy, quantity: 1 }])
      renderCart()
      expect(await screen.findByRole('heading', { name: 'Shopping cart (1)' })).toBeInTheDocument()
    })
    When('they choose 2 business days', async () => {
      shopper = userEvent.setup({ delay: null })
      await shopper.click(screen.getByRole('radio', { name: '2 business days' }))
    })
    Then('the shipping cost is "$24.00"', () => {
      expect(screen.getByText('$24.00')).toBeInTheDocument()
    })
    And('the total is "$45.92"', () => {
      expect(screen.getByText('$45.92')).toBeInTheDocument()
    })
  })

  Scenario('A leading zero is removed from the cart quantity', ({ Given, When, Then }) => {
    Given('the cart has one product', async () => {
      seedCart([{ product: product({ stock: 20 }), quantity: 1 }])
      renderCart()
      expect(await screen.findByRole('textbox', { name: 'Quantity' })).toBeInTheDocument()
    })
    When('they type "010" as the cart quantity', async () => {
      shopper = userEvent.setup({ delay: null })
      const field = screen.getByRole('textbox', { name: 'Quantity' })
      await shopper.clear(field)
      await shopper.type(field, '010')
    })
    Then('the cart quantity shows "10"', () => {
      expect(screen.getByRole('textbox', { name: 'Quantity' })).toHaveValue('10')
    })
  })
})
