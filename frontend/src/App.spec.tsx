import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import App from './App'
import { apiMock } from './test/api-mock'
import { product, seedCart, user } from './test/fixtures'
import './test/isolate'
import { signInShopper } from './test/render'

vi.mock('./services/api/api', async () => {
  const actual = await vi.importActual<typeof import('./services/api/api')>('./services/api/api')
  const { withApiMock } = await import('./test/mock-api')
  return withApiMock(actual)
})

function renderApp(path = '/') {
  window.history.pushState({}, '', path)
  return render(<App />)
}

describe('App', () => {
  it('sends a guest from the cart to the login form', async () => {
    renderApp('/cart')
    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument()
  })

  it('sends an unknown address back to the catalog', async () => {
    renderApp('/missing')
    expect(await screen.findByRole('heading', { name: 'Shop products' })).toBeInTheDocument()
  })

  it('shows the account page after sign-in', async () => {
    const userEvents = userEvent.setup({ delay: null })
    renderApp('/')
    await signInShopper()
    await userEvents.click(await screen.findByRole('link', { name: 'Account' }))
    expect(await screen.findByRole('heading', { name: 'Your account' })).toBeInTheDocument()
    expect(screen.getByText('Hello, Ada')).toBeInTheDocument()
  })

  it('counts every unit in the cart and shows admin only for an admin', async () => {
    seedCart([
      { product: product(), quantity: 2 },
      { product: product({ id: 'p2' }), quantity: 1 },
    ])
    const guest = renderApp('/')
    expect(await screen.findByRole('link', { name: '3 in cart' })).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'StoreAdmin' })).not.toBeInTheDocument()
    guest.unmount()

    apiMock.me.mockResolvedValue(user({ role: 'admin' }))
    renderApp('/')
    await signInShopper()
    expect(await screen.findByRole('link', { name: 'StoreAdmin' })).toBeInTheDocument()
  })
})
