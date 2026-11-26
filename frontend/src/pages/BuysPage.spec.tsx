import { act, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { apiMock } from '../test/api-mock'
import { order } from '../test/fixtures'
import '../test/isolate'
import { renderWithProviders } from '../test/render'
import { BuysPage } from './BuysPage'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

function renderOrders() {
  return renderWithProviders(<BuysPage />)
}

describe('BuysPage', () => {
  it('shows the address, arrival, and both actions for a future Stripe order', async () => {
    apiMock.listOrders.mockResolvedValue([order()])
    renderOrders()
    expect(await screen.findByRole('heading', { name: 'Order order-10' })).toBeInTheDocument()
    expect(screen.getByText(/1 Main St, Austin TX 78701, US/)).toBeInTheDocument()
    expect(screen.getByText(/Arrives/)).toBeInTheDocument()
    expect(screen.getByText(/5 business days/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Cancel order' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Refund payment' })).toBeInTheDocument()
  })

  it('refunds a Stripe payment and cancels before arrival', async () => {
    const user = userEvent.setup({ delay: null })
    apiMock.listOrders.mockResolvedValue([order()])
    apiMock.refundOrder.mockResolvedValue(order({ status: 'refunded' }))
    renderOrders()
    await screen.findByRole('button', { name: 'Refund payment' })
    await user.click(screen.getByRole('button', { name: 'Refund payment' }))
    expect(screen.getByRole('dialog', { name: 'Refund this payment?' })).toBeInTheDocument()
    expect(screen.getByRole('table', { name: 'Order order-10' })).toHaveTextContent('$24.32')
    await user.click(screen.getByRole('button', { name: 'Confirm refund' }))
    expect(apiMock.refundOrder).toHaveBeenCalledWith('order-100')
    expect(await screen.findByText('refunded')).toBeInTheDocument()

    apiMock.listOrders.mockResolvedValue([order()])
    apiMock.cancelOrder.mockResolvedValue(order({ status: 'cancelled' }))
    renderOrders()
    await screen.findByRole('button', { name: 'Cancel order' })
    await user.click(screen.getByRole('button', { name: 'Cancel order' }))
    expect(screen.getByRole('dialog', { name: 'Cancel this order?' })).toBeInTheDocument()
    expect(screen.getByRole('table', { name: 'Order order-10' })).toHaveTextContent('Total refund')
    await user.click(screen.getByRole('button', { name: 'Confirm cancel' }))
    expect(apiMock.cancelOrder).toHaveBeenCalledWith('order-100')
    expect(await screen.findByText('cancelled')).toBeInTheDocument()
  })

  it('does not refund when the shopper dismisses the confirm', async () => {
    const user = userEvent.setup({ delay: null })
    apiMock.listOrders.mockResolvedValue([order()])
    renderOrders()
    await screen.findByRole('button', { name: 'Refund payment' })
    await user.click(screen.getByRole('button', { name: 'Refund payment' }))
    await user.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(screen.queryByRole('dialog', { name: 'Refund this payment?' })).not.toBeInTheDocument()
    expect(apiMock.refundOrder).not.toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: 'Cancel order' }))
    expect(screen.getByText('Stripe will return the money to the card.')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(screen.queryByRole('dialog', { name: 'Cancel this order?' })).not.toBeInTheDocument()
    expect(apiMock.cancelOrder).not.toHaveBeenCalled()
  })

  it('hides cancel after arrival and hides refund for a fake payment', async () => {
    apiMock.listOrders.mockResolvedValue([
      order({ id: 'past-order', arrives_at: '2020-01-01T00:00:00.000Z' }),
      order({ id: 'fake-order', payment_provider: 'fake' }),
    ])
    renderOrders()
    expect(await screen.findByRole('heading', { name: 'Order past-ord' })).toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: 'Refund payment' })).toHaveLength(1)
    expect(screen.getAllByRole('button', { name: 'Cancel order' })).toHaveLength(1)
  })

  it('hides both actions when the order has no arrival date', async () => {
    apiMock.listOrders.mockResolvedValue([order({ arrives_at: '', status: 'pending', payment_provider: 'fake' })])
    renderOrders()
    expect(await screen.findByRole('heading', { name: 'Your orders' })).toBeInTheDocument()
    expect(screen.queryByText(/Arrives/)).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Cancel order' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Refund payment' })).not.toBeInTheDocument()
  })

  it('rates a paid product once', async () => {
    const user = userEvent.setup({ delay: null })
    apiMock.listOrders.mockResolvedValue([order()])
    apiMock.rateOrder.mockResolvedValue(order({ rated_product_ids: ['p1'] }))
    renderOrders()
    await screen.findByRole('button', { name: 'Rate' })
    await user.selectOptions(screen.getByRole('combobox', { name: 'Rating' }), '4')
    await user.type(screen.getByPlaceholderText('Comment (optional)'), 'Nice')
    await user.click(screen.getByRole('button', { name: 'Rate' }))
    expect(apiMock.rateOrder).toHaveBeenCalledWith('order-100', 'p1', 4, 'Nice')
    expect(await screen.findByText('Rated')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Rate' })).not.toBeInTheDocument()
  })

  it('keeps the list visible when a later refund fails', async () => {
    const user = userEvent.setup({ delay: null })
    apiMock.listOrders.mockResolvedValue([order()])
    apiMock.refundOrder.mockRejectedValue(new Error('stripe down'))
    renderOrders()
    await screen.findByRole('button', { name: 'Refund payment' })
    await user.click(screen.getByRole('button', { name: 'Refund payment' }))
    await user.click(screen.getByRole('button', { name: 'Confirm refund' }))
    expect(await screen.findByText('stripe down')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Your orders' })).toBeInTheDocument()
  })

  it('replaces the page when the first load fails and shows an empty list', async () => {
    apiMock.listOrders.mockRejectedValue(new Error('down'))
    renderOrders()
    expect(await screen.findByText('down')).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: 'Your orders' })).not.toBeInTheDocument()

    apiMock.listOrders.mockResolvedValue([])
    renderOrders()
    expect(await screen.findByText('You have not placed an order yet.')).toBeInTheDocument()
  })

  it('falls back to the total when an old order has no subtotal', async () => {
    apiMock.listOrders.mockResolvedValue([order({ subtotal: 0, shipping: 0, shipping_tax: 0, total: 10 })])
    renderOrders()
    await screen.findByRole('heading', { name: 'Your orders' })
    expect(screen.getByText('Subtotal').parentElement).toHaveTextContent('$10.00')
  })

  it('reports a cancel or rating failure and closes the dialog with Escape', async () => {
    const user = userEvent.setup({ delay: null })
    apiMock.listOrders.mockResolvedValue([order()])
    apiMock.cancelOrder.mockRejectedValue('nope')
    apiMock.refundOrder.mockRejectedValue('nope')
    apiMock.rateOrder.mockRejectedValue('nope')
    renderOrders()
    await screen.findByRole('button', { name: 'Cancel order' })
    await user.click(screen.getByRole('button', { name: 'Cancel order' }))
    await user.keyboard('{Escape}')
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Cancel order' }))
    await user.click(screen.getByRole('button', { name: 'Confirm cancel' }))
    expect(await screen.findByText('Cancel failed')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Rate' }))
    expect(await screen.findByText('Rating failed')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Refund payment' }))
    await user.click(screen.getByRole('button', { name: 'Confirm refund' }))
    expect(await screen.findByText('Refund failed')).toBeInTheDocument()
  })

  it('shows a pending cancel without a Stripe refund and an address with no region', async () => {
    const user = userEvent.setup({ delay: null })
    apiMock.listOrders.mockResolvedValue([
      order({
        status: 'pending',
        payment_provider: 'fake',
        address: { line1: '1 Main St', city: 'Austin', region: '', postal_code: '78701', country: 'US' },
      }),
    ])
    apiMock.cancelOrder.mockResolvedValue(order({ status: 'cancelled' }))
    renderOrders()
    expect(await screen.findByText(/1 Main St, Austin 78701, US/)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Cancel order' }))
    expect(screen.getByText('This order will not arrive.')).toBeInTheDocument()
    expect(screen.getByText('Order total')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Confirm cancel' }))
    expect(await screen.findByText('cancelled')).toBeInTheDocument()
  })

  it('shows a loading state', async () => {
    let resolveOrders: (value: ReturnType<typeof order>[]) => void = () => {}
    apiMock.listOrders.mockReturnValue(
      new Promise((resolve) => {
        resolveOrders = resolve
      }),
    )
    renderOrders()
    expect(screen.getByText('Loading orders…')).toBeInTheDocument()
    await act(async () => {
      resolveOrders([])
    })
    expect(await screen.findByText('You have not placed an order yet.')).toBeInTheDocument()
  })
})
