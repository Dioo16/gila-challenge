import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'
import { AuthProvider } from '../services/auth/auth'
import { createUserWithEmailAndPassword, updateProfile } from '../test/firebase-mock'
import '../test/isolate'
import { signInShopper } from '../test/render'
import { RegisterPage } from './RegisterPage'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

function renderRegister() {
  return render(
    <AuthProvider>
      <MemoryRouter initialEntries={['/register']}>
        <Routes>
          <Route path="/register" element={<RegisterPage />} />
          <Route path="/" element={<p>home</p>} />
        </Routes>
      </MemoryRouter>
    </AuthProvider>,
  )
}

async function fillAccount(user: ReturnType<typeof userEvent.setup>, password = 'secret1') {
  await user.type(screen.getByRole('textbox', { name: 'Name' }), 'Ada')
  await user.type(screen.getByRole('textbox', { name: 'Email' }), 'ada@example.com')
  await user.type(screen.getByLabelText('Password'), password)
}

describe('RegisterPage', () => {
  it('shows the create account form', async () => {
    renderRegister()
    expect(await screen.findByRole('heading', { name: 'Create account' })).toBeInTheDocument()
    expect(screen.getByText(/does not save the password/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Sign in' })).toHaveAttribute('href', '/login')
  })

  it('requires a password of at least 6 characters', async () => {
    renderRegister()
    await screen.findByRole('heading', { name: 'Create account' })
    expect(screen.getByLabelText('Password')).toHaveAttribute('minLength', '6')
  })

  it('creates the account and sends the trimmed name to Firebase', async () => {
    const user = userEvent.setup({ delay: null })
    renderRegister()
    await screen.findByRole('heading', { name: 'Create account' })
    await fillAccount(user)
    await user.click(screen.getByRole('button', { name: 'Create account' }))
    expect(await screen.findByText('home')).toBeInTheDocument()
    expect(updateProfile).toHaveBeenCalledWith(expect.anything(), { displayName: 'Ada' })
  })

  it('explains an email that is already registered', async () => {
    const user = userEvent.setup({ delay: null })
    createUserWithEmailAndPassword.mockRejectedValueOnce(
      Object.assign(new Error('exists'), { code: 'auth/email-already-in-use' }),
    )
    renderRegister()
    await screen.findByRole('heading', { name: 'Create account' })
    await fillAccount(user)
    await user.click(screen.getByRole('button', { name: 'Create account' }))
    expect(await screen.findByText('An account with this email already exists')).toBeInTheDocument()
  })

  it('leaves the form when the shopper is already signed in', async () => {
    renderRegister()
    await signInShopper()
    expect(await screen.findByText('home')).toBeInTheDocument()
  })
})
