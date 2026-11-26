import { fireEvent, screen, waitFor } from '@testing-library/react'
import { describeFeature, loadFeature } from '@amiceli/vitest-cucumber'
import { expect, vi } from 'vitest'
import { CatalogPage } from '../pages/CatalogPage'
import { apiMock } from '../test/api-mock'
import { featurePath, finishScenarios } from '../test/feature'
import { product, review, searchResult } from '../test/fixtures'
import { resetBrowser } from '../test/reset'
import { renderWithProviders } from '../test/render'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

const feature = await loadFeature(featurePath(import.meta.url, 'catalog.feature'))

describeFeature(feature, ({ Scenario, BeforeEachScenario, AfterEachScenario }) => {
  BeforeEachScenario(() => {
    resetBrowser()
  })
  finishScenarios(AfterEachScenario)

  Scenario('Review count is shown beside the rating', ({ Given, When, Then }) => {
    Given('the catalog lists "Air Purifier" with 2 reviews', () => {
      apiMock.searchProducts.mockResolvedValue(
        searchResult([
          product({
            reviews: [review({ rating: 5 }), review({ author: 'Owen', rating: 4, comment: 'Good' })],
          }),
        ]),
      )
    })
    When('the shopper views the catalog', () => {
      renderWithProviders(<CatalogPage />)
    })
    Then('they see the score "4.5" and the count "(2)"', async () => {
      expect(await screen.findByText('4.5')).toBeInTheDocument()
      expect(screen.getByText('(2)')).toBeInTheDocument()
    })
  })

  Scenario('A rating filter is sent to the search', ({ Given, When, Then }) => {
    Given('the catalog lists products', async () => {
      apiMock.searchProducts.mockResolvedValue(searchResult([product()]))
      renderWithProviders(<CatalogPage />)
      expect(await screen.findByRole('heading', { name: 'Air Purifier' })).toBeInTheDocument()
    })
    When('the shopper chooses 4 stars and up', async () => {
      const radio = screen.getByRole('radio', { name: /4\.0 out of 5 stars/ })
      fireEvent.click(radio)
      await waitFor(() => {
        expect(radio).toBeChecked()
      })
    })
    Then('the search asks for a minimum rating of 4', async () => {
      await waitFor(() => {
        const params = apiMock.searchProducts.mock.calls.at(-1)?.[0]
        expect(params?.get('min_rating')).toBe('4')
      })
    })
  })

  Scenario('An empty catalog explains that nothing matched', ({ Given, When, Then }) => {
    Given('the catalog has no products', () => {
      apiMock.searchProducts.mockResolvedValue(searchResult([]))
    })
    When('the shopper views the catalog', () => {
      renderWithProviders(<CatalogPage />)
    })
    Then('they see that no products match', async () => {
      expect(await screen.findByText('No products match your filters.')).toBeInTheDocument()
    })
  })
})
