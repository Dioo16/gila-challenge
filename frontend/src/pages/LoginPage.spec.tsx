import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'
import { AuthProvider } from '../services/auth/auth'
import { signInWithEmailAndPassword } from '../test/firebase-mock'
import '../test/isolate'
import { signInShopper } from '../test/render'
import { LoginPage } from './LoginPage'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

function renderLogin(state?: { from: string }) {
  return render(
    <AuthProvider>
      <MemoryRouter initialEntries={[{ pathname: '/login', state }]}>
        <Routes>
          <Route path="/login" element={<LoginPage />} />
          <Route path="/cart" element={<p>cart ready</p>} />
          <Route path="/" element={<p>home</p>} />
        </Routes>
      </MemoryRouter>
    </AuthProvider>,
  )
}

describe('LoginPage', () => {
  it('shows the sign-in form and a link to create an account', async () => {
    renderLogin()
    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Create account' })).toHaveAttribute('href', '/register')
  })

  it('does not submit an empty form', async () => {
    const user = userEvent.setup({ delay: null })
    renderLogin()
    await screen.findByRole('heading', { name: 'Sign in' })
    await user.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(signInWithEmailAndPassword).not.toHaveBeenCalled()
  })

  it('explains an unknown password', async () => {
    const user = userEvent.setup({ delay: null })
    signInWithEmailAndPassword.mockRejectedValueOnce(
      Object.assign(new Error('bad'), { code: 'auth/invalid-credential' }),
    )
    renderLogin()
    await screen.findByRole('heading', { name: 'Sign in' })
    await user.type(screen.getByRole('textbox', { name: 'Email' }), 'ada@example.com')
    await user.type(screen.getByLabelText('Password'), 'secret1')
    await user.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(await screen.findByText('Invalid email or password')).toBeInTheDocument()
  })

  it('returns to the page that asked for a sign-in', async () => {
    const user = userEvent.setup({ delay: null })
    renderLogin({ from: '/cart' })
    await screen.findByRole('heading', { name: 'Sign in' })
    await user.type(screen.getByRole('textbox', { name: 'Email' }), 'ada@example.com')
    await user.type(screen.getByLabelText('Password'), 'secret1')
    await user.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(await screen.findByText('cart ready')).toBeInTheDocument()
  })

  it('skips the form when the shopper is already signed in', async () => {
    renderLogin({ from: '/cart' })
    await signInShopper()
    expect(await screen.findByText('cart ready')).toBeInTheDocument()
  })
})
