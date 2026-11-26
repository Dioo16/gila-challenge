import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describeFeature, loadFeature } from '@amiceli/vitest-cucumber'
import { expect, vi } from 'vitest'
import { BuysPage } from '../pages/BuysPage'
import { apiMock } from '../test/api-mock'
import { featurePath, finishScenarios } from '../test/feature'
import { order } from '../test/fixtures'
import { resetBrowser } from '../test/reset'
import { renderWithProviders } from '../test/render'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

const feature = await loadFeature(featurePath(import.meta.url, 'orders.feature'))

function show(next = order()) {
  apiMock.listOrders.mockResolvedValue([next])
  renderWithProviders(<BuysPage />)
}

describeFeature(feature, ({ Scenario, BeforeEachScenario, AfterEachScenario }) => {
  BeforeEachScenario(() => {
    resetBrowser()
  })
  finishScenarios(AfterEachScenario)
  let shopper = userEvent.setup({ delay: null })

  Scenario('A paid Stripe order can be refunded and cancelled before it arrives', ({ Given, When, Then, And }) => {
    Given('a paid Stripe order that arrives in the future', async () => {
      show()
      expect(await screen.findByRole('heading', { name: 'Your orders' })).toBeInTheDocument()
    })
    When('they view their orders', () => {
      expect(screen.getByRole('heading', { name: 'Order order-10' })).toBeInTheDocument()
    })
    Then('they can cancel the order', () => {
      expect(screen.getByRole('button', { name: 'Cancel order' })).toBeInTheDocument()
    })
    And('they can refund the payment', () => {
      expect(screen.getByRole('button', { name: 'Refund payment' })).toBeInTheDocument()
    })
  })

  Scenario('Cancel is hidden after the arrival date', ({ Given, When, Then, And }) => {
    Given('a paid Stripe order that already arrived', async () => {
      show(order({ arrives_at: '2020-01-01T00:00:00.000Z' }))
      expect(await screen.findByRole('heading', { name: 'Your orders' })).toBeInTheDocument()
    })
    When('they view their orders', () => {
      expect(screen.getByText('paid')).toBeInTheDocument()
    })
    Then('they cannot cancel the order', () => {
      expect(screen.queryByRole('button', { name: 'Cancel order' })).not.toBeInTheDocument()
    })
    And('they can still refund the payment', () => {
      expect(screen.getByRole('button', { name: 'Refund payment' })).toBeInTheDocument()
    })
  })

  Scenario('A paid product can be rated', ({ Given, When, Then }) => {
    Given('a paid order with an unrated product', async () => {
      show()
      expect(await screen.findByRole('button', { name: 'Rate' })).toBeInTheDocument()
    })
    When('they rate it 4 stars', async () => {
      apiMock.rateOrder.mockResolvedValue(order({ rated_product_ids: ['p1'] }))
      shopper = userEvent.setup({ delay: null })
      await shopper.selectOptions(screen.getByRole('combobox', { name: 'Rating' }), '4')
      await shopper.type(screen.getByPlaceholderText('Comment (optional)'), 'Nice')
      await shopper.click(screen.getByRole('button', { name: 'Rate' }))
    })
    Then('the order shows that it was rated', async () => {
      expect(await screen.findByText('Rated')).toBeInTheDocument()
    })
  })

  Scenario('A failed refund stays on the orders page', ({ Given, When, Then }) => {
    Given('a paid Stripe order that arrives in the future', async () => {
      show()
      expect(await screen.findByRole('button', { name: 'Refund payment' })).toBeInTheDocument()
    })
    When('a refund fails', async () => {
      apiMock.refundOrder.mockRejectedValue(new Error('stripe down'))
      shopper = userEvent.setup({ delay: null })
      await shopper.click(screen.getByRole('button', { name: 'Refund payment' }))
      await shopper.click(screen.getByRole('button', { name: 'Confirm refund' }))
    })
    Then('they still see their orders and the error', async () => {
      expect(await screen.findByText('stripe down')).toBeInTheDocument()
      expect(screen.getByRole('heading', { name: 'Your orders' })).toBeInTheDocument()
    })
  })
})
