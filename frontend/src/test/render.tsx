import { act, render, type RenderResult } from '@testing-library/react'
import { type ReactNode } from 'react'
import { MemoryRouter } from 'react-router-dom'
import { AuthProvider } from '../services/auth/auth'
import { CartProvider } from '../services/cart/cart'
import { fakeFirebaseUser, emitFirebaseUser, type FakeUser } from './firebase-mock'

export function renderWithProviders(ui: ReactNode, path = '/'): RenderResult {
  return render(
    <AuthProvider>
      <CartProvider>
        <MemoryRouter initialEntries={[path]}>{ui}</MemoryRouter>
      </CartProvider>
    </AuthProvider>,
  )
}

export async function signInShopper(overrides: Partial<FakeUser> = {}) {
  await act(async () => {
    await emitFirebaseUser(fakeFirebaseUser(overrides))
  })
}
