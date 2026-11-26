import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi } from 'vitest'
import { describe, expect, it } from 'vitest'
import { AuthProvider, authErrorMessage, useAuth } from './auth'
import { apiMock } from '../../test/api-mock'
import {
  createUserWithEmailAndPassword,
  emitFirebaseUser,
  fakeFirebaseUser,
  signInWithEmailAndPassword,
  updateProfile,
} from '../../test/firebase-mock'
import { user } from '../../test/fixtures'
import '../../test/isolate'
import { act } from 'react'

vi.mock('../api/api', async () => {
  const actual = await vi.importActual<typeof import('../api/api')>('../api/api')
  const { withApiMock } = await import('../../test/mock-api')
  return withApiMock(actual)
})

function Session() {
  const auth = useAuth()
  if (auth.loading) return <p>loading</p>
  return (
    <div>
      <p>{auth.user ? `${auth.user.name}:${auth.user.role}:${auth.isAdmin}` : 'guest'}</p>
      <button type="button" onClick={() => void auth.login(' ada@example.com ', 'secret1')}>
        do login
      </button>
      <button type="button" onClick={() => void auth.register(' Ada ', ' ada@example.com ', 'secret1')}>
        do register
      </button>
      <button type="button" onClick={() => void auth.register('   ', ' ada@example.com ', 'secret1')}>
        register blank
      </button>
      <button type="button" onClick={() => auth.logout()}>
        do logout
      </button>
    </div>
  )
}

describe('authErrorMessage', () => {
  it('explains Firebase auth codes', () => {
    const cases: Array<[string, string]> = [
      ['auth/email-already-in-use', 'An account with this email already exists'],
      ['auth/invalid-credential', 'Invalid email or password'],
      ['auth/wrong-password', 'Invalid email or password'],
      ['auth/user-not-found', 'Invalid email or password'],
      ['auth/weak-password', 'Password must be at least 6 characters'],
      ['auth/invalid-email', 'Email is invalid'],
      ['auth/operation-not-allowed', 'Email and password sign-in is disabled in the Firebase project'],
      ['auth/configuration-not-found', 'enable Email/Password'],
    ]
    for (const [code, text] of cases) {
      expect(authErrorMessage({ code })).toContain(text)
    }
    expect(authErrorMessage(new Error('boom'))).toBe('boom')
    expect(authErrorMessage('x')).toBe('Authentication failed')
  })
})

describe('AuthProvider', () => {
  it('starts as a guest and stores the Firebase token after sign-in', async () => {
    const userEvents = userEvent.setup({ delay: null })
    render(
      <AuthProvider>
        <Session />
      </AuthProvider>,
    )
    expect(await screen.findByText('guest')).toBeInTheDocument()
    expect(localStorage.getItem('marketforge.token')).toBeNull()
    await userEvents.click(screen.getByRole('button', { name: 'do login' }))
    expect(await screen.findByText('Ada:customer:false')).toBeInTheDocument()
    expect(localStorage.getItem('marketforge.token')).toBe('firebase-id-token')
    expect(signInWithEmailAndPassword).toHaveBeenCalledWith(expect.anything(), 'ada@example.com', 'secret1')
  })

  it('uses the API role and falls back when Firebase has no display name', async () => {
    apiMock.me.mockResolvedValue(user({ role: 'admin', name: 'Store Check' }))
    signInWithEmailAndPassword.mockImplementationOnce(async () => {
      const next = fakeFirebaseUser({ displayName: null })
      await emitFirebaseUser(next)
      return { user: next }
    })
    const userEvents = userEvent.setup({ delay: null })
    render(
      <AuthProvider>
        <Session />
      </AuthProvider>,
    )
    await screen.findByText('guest')
    await userEvents.click(screen.getByRole('button', { name: 'do login' }))
    expect(await screen.findByText('Store Check:admin:true')).toBeInTheDocument()
  })

  it('names the shopper from the email, then Account', async () => {
    render(
      <AuthProvider>
        <Session />
      </AuthProvider>,
    )
    await screen.findByText('guest')
    await act(async () => {
      await emitFirebaseUser(fakeFirebaseUser({ displayName: null, email: 'ada@example.com' }))
    })
    expect(await screen.findByText('ada@example.com:customer:false')).toBeInTheDocument()
    await act(async () => {
      await emitFirebaseUser(fakeFirebaseUser({ displayName: null, email: null }))
    })
    expect(await screen.findByText('Account:customer:false')).toBeInTheDocument()
  })

  it('drops the session when the token cannot be read', async () => {
    localStorage.setItem('marketforge.token', 'stale')
    render(
      <AuthProvider>
        <Session />
      </AuthProvider>,
    )
    await screen.findByText('guest')
    await act(async () => {
      await emitFirebaseUser(
        fakeFirebaseUser({
          getIdToken: async () => {
            throw new Error('expired')
          },
        }),
      )
    })
    expect(await screen.findByText('guest')).toBeInTheDocument()
    expect(localStorage.getItem('marketforge.token')).toBeNull()
  })

  it('trims the name sent to Firebase and logs out', async () => {
    const userEvents = userEvent.setup({ delay: null })
    render(
      <AuthProvider>
        <Session />
      </AuthProvider>,
    )
    await screen.findByText('guest')
    await userEvents.click(screen.getByRole('button', { name: 'do register' }))
    expect(createUserWithEmailAndPassword).toHaveBeenCalledWith(expect.anything(), 'ada@example.com', 'secret1')
    expect(updateProfile).toHaveBeenCalledWith(expect.anything(), { displayName: 'Ada' })
    await userEvents.click(screen.getByRole('button', { name: 'do logout' }))
    expect(await screen.findByText('guest')).toBeInTheDocument()
    expect(localStorage.getItem('marketforge.token')).toBeNull()
  })

  it('skips the profile update when the name is blank', async () => {
    const userEvents = userEvent.setup({ delay: null })
    render(
      <AuthProvider>
        <Session />
      </AuthProvider>,
    )
    await screen.findByText('guest')
    updateProfile.mockClear()
    await userEvents.click(screen.getByRole('button', { name: 'register blank' }))
    expect(createUserWithEmailAndPassword).toHaveBeenCalled()
    expect(updateProfile).not.toHaveBeenCalled()
  })

  it('requires a provider', () => {
    function Bare() {
      useAuth()
      return null
    }
    expect(() => render(<Bare />)).toThrow(/AuthProvider/)
  })
})
