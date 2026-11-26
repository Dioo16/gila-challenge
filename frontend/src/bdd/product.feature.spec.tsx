import { render, screen, type RenderResult } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describeFeature, loadFeature } from '@amiceli/vitest-cucumber'
import { MemoryRouter } from 'react-router-dom'
import { expect, vi } from 'vitest'
import App from '../App'
import { ProductCard } from '../components/ProductCard'
import { CartProvider } from '../services/cart/cart'
import { featurePath, finishScenarios } from '../test/feature'
import { product } from '../test/fixtures'
import { resetBrowser } from '../test/reset'
import { signInShopper } from '../test/render'
import { apiMock } from '../test/api-mock'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

const feature = await loadFeature(featurePath(import.meta.url, 'product.feature'))

function openShop(path: string) {
  window.history.pushState({}, '', path)
  return render(<App />)
}

describeFeature(feature, ({ Scenario, BeforeEachScenario, AfterEachScenario }) => {
  BeforeEachScenario(() => {
    resetBrowser()
  })
  finishScenarios(AfterEachScenario)
  let shopper = userEvent.setup({ delay: null })
  let view: RenderResult | null = null

  Scenario('Go to cart opens the cart', ({ Given, When, And, Then }) => {
    Given('"Air Purifier" is available', () => {
      apiMock.getProduct.mockResolvedValue(product())
    })
    When('they open the product', async () => {
      view = openShop('/products/p1')
      expect(await screen.findByRole('heading', { name: 'Air Purifier' })).toBeInTheDocument()
    })
    And('the shopper is signed in', async () => {
      await signInShopper()
      expect(await screen.findByRole('link', { name: 'Account' })).toBeInTheDocument()
    })
    And('they choose Go to cart', async () => {
      shopper = userEvent.setup({ delay: null })
      await shopper.click(screen.getByRole('link', { name: 'Go to cart' }))
    })
    Then('they see the shopping cart', async () => {
      expect(await screen.findByRole('heading', { name: 'Your cart is empty' })).toBeInTheDocument()
    })
  })

  Scenario('The quantity field drops a leading zero', ({ Given, When, And, Then }) => {
    Given('"Air Purifier" is available', () => {
      apiMock.getProduct.mockResolvedValue(product({ stock: 16 }))
    })
    When('they open the product', async () => {
      openShop('/products/p1')
      expect(await screen.findByRole('heading', { name: 'Air Purifier' })).toBeInTheDocument()
    })
    And('they type "010" as the quantity', async () => {
      shopper = userEvent.setup({ delay: null })
      const field = screen.getByRole('textbox', { name: 'Quantity' })
      await shopper.clear(field)
      await shopper.type(field, '010')
    })
    Then('the quantity field shows "10"', () => {
      expect(screen.getByRole('textbox', { name: 'Quantity' })).toHaveValue('10')
    })
  })

  Scenario('A script tag in the product name is not rendered', ({ Given, When, Then }) => {
    Given('a product name contains a script tag', () => {
      apiMock.getProduct.mockResolvedValue(product({ name: "<script>alert('xss')</script>" }))
    })
    When('the storefront displays the product name', () => {
      view?.unmount()
      view = render(
        <CartProvider>
          <MemoryRouter>
            <ProductCard product={product({ name: "<script>alert('xss')</script>" })} />
          </MemoryRouter>
        </CartProvider>,
      )
    })
    Then('the script tag is not rendered', () => {
      if (!view) throw new Error('product card was not rendered')
      expect(screen.getByRole('heading', { name: "alert('xss')" })).toBeInTheDocument()
      expect(view.container.querySelector('script')).toBeNull()
    })
  })
})
