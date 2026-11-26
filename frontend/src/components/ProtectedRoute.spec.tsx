import { render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'
import { AuthProvider } from '../services/auth/auth'
import { apiMock } from '../test/api-mock'
import { setAutoGuest } from '../test/firebase-mock'
import { user } from '../test/fixtures'
import '../test/isolate'
import { signInShopper } from '../test/render'
import { ProtectedRoute } from './ProtectedRoute'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

function renderRoute(path: string, adminOnly = false) {
  return render(
    <AuthProvider>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="/" element={<p>home</p>} />
          <Route path="/login" element={<p>login form</p>} />
          <Route
            path="/private"
            element={
              <ProtectedRoute adminOnly={adminOnly}>
                <p>private page</p>
              </ProtectedRoute>
            }
          />
        </Routes>
      </MemoryRouter>
    </AuthProvider>,
  )
}

describe('ProtectedRoute', () => {
  it('waits while auth is loading', () => {
    setAutoGuest(false)
    renderRoute('/private')
    expect(screen.getByText('Loading…')).toBeInTheDocument()
  })

  it('sends a guest to the login form', async () => {
    renderRoute('/private')
    expect(await screen.findByText('login form')).toBeInTheDocument()
  })

  it('shows the page to the signed-in shopper', async () => {
    setAutoGuest(false)
    renderRoute('/private')
    await signInShopper()
    expect(await screen.findByText('private page')).toBeInTheDocument()
  })

  it('sends a customer away from an admin page and lets an admin through', async () => {
    setAutoGuest(false)
    renderRoute('/private', true)
    await signInShopper()
    expect(await screen.findByText('home')).toBeInTheDocument()

    setAutoGuest(false)
    apiMock.me.mockResolvedValue(user({ role: 'admin' }))
    renderRoute('/private', true)
    await signInShopper()
    expect(await screen.findByText('private page')).toBeInTheDocument()
  })
})
