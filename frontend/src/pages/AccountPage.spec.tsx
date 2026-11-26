import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'
import { AuthProvider } from '../services/auth/auth'
import { fakeFirebaseUser, signOut } from '../test/firebase-mock'
import '../test/isolate'
import { signInShopper } from '../test/render'
import { AccountPage } from './AccountPage'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

function renderAccount() {
  return render(
    <AuthProvider>
      <MemoryRouter initialEntries={['/account']}>
        <Routes>
          <Route path="/account" element={<AccountPage />} />
          <Route path="/" element={<p>home</p>} />
        </Routes>
      </MemoryRouter>
    </AuthProvider>,
  )
}

describe('AccountPage', () => {
  it('shows the Firebase profile and logs out', async () => {
    const user = userEvent.setup({ delay: null })
    renderAccount()
    expect(screen.getByText('Loading account…')).toBeInTheDocument()
    await signInShopper()
    expect(await screen.findByRole('heading', { name: 'Your account' })).toBeInTheDocument()
    expect(screen.getByText('Ada')).toBeInTheDocument()
    expect(screen.getByText('ada@example.com')).toBeInTheDocument()
    expect(screen.getByText('uid-1')).toBeInTheDocument()
    expect(screen.getByText('Yes')).toBeInTheDocument()
    expect(screen.getByText('password')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Logout' }))
    expect(await screen.findByText('home')).toBeInTheDocument()
    expect(signOut).toHaveBeenCalled()
  })

  it('shows a photo when Firebase has one', async () => {
    renderAccount()
    await signInShopper(fakeFirebaseUser({ photoURL: 'https://example.com/a.png' }))
    expect(await screen.findByRole('presentation')).toHaveAttribute('src', 'https://example.com/a.png')
  })

  it('fills the empty profile fields', async () => {
    renderAccount()
    await signInShopper(
      fakeFirebaseUser({
        displayName: '',
        email: '',
        emailVerified: false,
        metadata: {},
        providerData: [],
      }),
    )
    expect(await screen.findAllByText('Not set')).toHaveLength(2)
    expect(screen.getByText('No')).toBeInTheDocument()
    expect(screen.getByText('Unknown')).toBeInTheDocument()
    expect(screen.getByText('firebase')).toBeInTheDocument()
  })
})
