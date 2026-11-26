import '@testing-library/jest-dom/vitest'
import { vi } from 'vitest'

vi.mock('firebase/app', () => ({
  initializeApp: () => ({ name: 'test' }),
}))

vi.mock('firebase/analytics', () => ({
  getAnalytics: vi.fn(() => ({})),
  isSupported: vi.fn(() => Promise.resolve(false)),
}))

vi.mock('firebase/auth', async () => {
  const mock = await import('./firebase-mock')
  return {
    getAuth: () => ({ name: 'auth' }),
    onIdTokenChanged: mock.onIdTokenChanged,
    signInWithEmailAndPassword: mock.signInWithEmailAndPassword,
    createUserWithEmailAndPassword: mock.createUserWithEmailAndPassword,
    updateProfile: mock.updateProfile,
    signOut: mock.signOut,
  }
})
