import { Route, Routes } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'
import { apiMock } from '../test/api-mock'
import { order, product, readCart, seedCart } from '../test/fixtures'
import '../test/isolate'
import { renderWithProviders } from '../test/render'
import { CheckoutCancelPage, CheckoutSuccessPage } from './CheckoutResultPage'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

describe('checkout result', () => {
  it('clears the cart only after the order is paid', async () => {
    seedCart([{ product: product(), quantity: 1 }])
    apiMock.confirmOrder.mockResolvedValue(order({ status: 'paid', total: 24.32 }))
    renderWithProviders(
      <Routes>
        <Route path="/checkout/success" element={<CheckoutSuccessPage />} />
      </Routes>,
      '/checkout/success?order_id=order-100',
    )
    expect(screen.getByText('Confirming your order…')).toBeInTheDocument()
    expect(await screen.findByRole('heading', { name: 'Thank you' })).toBeInTheDocument()
    expect(screen.getByText('order-100')).toBeInTheDocument()
    expect(screen.getByText('paid')).toBeInTheDocument()
    expect(screen.getByText('Air Purifier × 1')).toBeInTheDocument()
    expect(screen.getByText('Total $24.32')).toBeInTheDocument()
    expect(readCart()).toEqual([])
    expect(apiMock.confirmOrder).toHaveBeenCalledWith('order-100')

    seedCart([{ product: product(), quantity: 2 }])
    apiMock.confirmOrder.mockResolvedValue(order({ status: 'pending' }))
    renderWithProviders(
      <Routes>
        <Route path="/checkout/success" element={<CheckoutSuccessPage />} />
      </Routes>,
      '/checkout/success?order_id=order-100',
    )
    expect(await screen.findByText('pending')).toBeInTheDocument()
    expect(readCart()).toHaveLength(1)
  })

  it('reports a missing order id', async () => {
    renderWithProviders(
      <Routes>
        <Route path="/checkout/success" element={<CheckoutSuccessPage />} />
      </Routes>,
      '/checkout/success',
    )
    expect(await screen.findByText('Missing order id')).toBeInTheDocument()
    expect(apiMock.confirmOrder).not.toHaveBeenCalled()
  })

  it('shows a confirm error', async () => {
    apiMock.confirmOrder.mockRejectedValue(new Error('not paid'))
    renderWithProviders(
      <Routes>
        <Route path="/checkout/success" element={<CheckoutSuccessPage />} />
      </Routes>,
      '/checkout/success?order_id=order-100',
    )
    expect(await screen.findByText('not paid')).toBeInTheDocument()
  })

  it('releases the order when checkout is cancelled', async () => {
    apiMock.cancelOrder.mockResolvedValue(order({ status: 'cancelled' }))
    renderWithProviders(
      <Routes>
        <Route path="/checkout/cancel" element={<CheckoutCancelPage />} />
      </Routes>,
      '/checkout/cancel?order_id=order-100',
    )
    expect(await screen.findByText('Order order-100 marked as cancelled.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Return to cart' })).toHaveAttribute('href', '/cart')
    expect(apiMock.cancelOrder).toHaveBeenCalledWith('order-100')
  })

  it('keeps the cancel message when there is no order id', async () => {
    renderWithProviders(
      <Routes>
        <Route path="/checkout/cancel" element={<CheckoutCancelPage />} />
      </Routes>,
      '/checkout/cancel',
    )
    expect(await screen.findByText('Checkout cancelled. Reserved stock is being released.')).toBeInTheDocument()
    expect(apiMock.cancelOrder).not.toHaveBeenCalled()
  })

  it('shows the cancel error', async () => {
    apiMock.cancelOrder.mockRejectedValue(new Error('already released'))
    renderWithProviders(
      <Routes>
        <Route path="/checkout/cancel" element={<CheckoutCancelPage />} />
      </Routes>,
      '/checkout/cancel?order_id=order-100',
    )
    expect(await screen.findByText('already released')).toBeInTheDocument()
  })
})
