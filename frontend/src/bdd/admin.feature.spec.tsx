import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describeFeature, loadFeature } from '@amiceli/vitest-cucumber'
import { expect, vi } from 'vitest'
import { AdminProductsPage } from '../pages/AdminProductsPage'
import { apiMock } from '../test/api-mock'
import { featurePath, finishScenarios } from '../test/feature'
import { product, searchResult } from '../test/fixtures'
import { resetBrowser } from '../test/reset'
import { renderWithProviders } from '../test/render'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

const feature = await loadFeature(featurePath(import.meta.url, 'admin.feature'))

describeFeature(feature, ({ Scenario, BeforeEachScenario, AfterEachScenario }) => {
  BeforeEachScenario(() => {
    resetBrowser()
  })
  finishScenarios(AfterEachScenario)
  let created = false
  let shopper = userEvent.setup({ delay: null })

  Scenario('Admin creates a product', ({ Given, When, Then }) => {
    Given('the admin catalog is empty', async () => {
      created = false
      apiMock.searchProducts.mockImplementation(async () =>
        created ? searchResult([product({ name: 'Desk Lamp', sku: 'DL-1' })]) : searchResult([]),
      )
      apiMock.createProduct.mockImplementation(async () => {
        created = true
        return product({ name: 'Desk Lamp', sku: 'DL-1' })
      })
      renderWithProviders(<AdminProductsPage />)
      expect(await screen.findByRole('heading', { name: 'Create product' })).toBeInTheDocument()
    })
    When('they create a product named "Desk Lamp"', async () => {
      shopper = userEvent.setup({ delay: null })
      await shopper.type(screen.getByRole('textbox', { name: 'SKU' }), 'DL-1')
      await shopper.type(screen.getByRole('textbox', { name: 'Name' }), 'Desk Lamp')
      await shopper.click(screen.getByRole('button', { name: 'Create' }))
    })
    Then('the catalog shows "Desk Lamp"', async () => {
      expect(await screen.findByRole('cell', { name: 'Desk Lamp' })).toBeInTheDocument()
    })
  })

  Scenario('A script tag in a product name is shown as text', ({ Given, When, Then }) => {
    Given('the catalog has a product named with a script tag', () => {
      apiMock.searchProducts.mockResolvedValue(
        searchResult([product({ name: "<script>alert('xss')</script>" })]),
      )
    })
    When('they view the admin catalog', () => {
      renderWithProviders(<AdminProductsPage />)
    })
    Then('the script tag is not rendered', async () => {
      expect(await screen.findByText("alert('xss')")).toBeInTheDocument()
      expect(document.querySelector('script')).toBeNull()
    })
  })
})
