import { vi } from 'vitest'

export type FakeUser = {
  uid: string
  email: string | null
  displayName: string | null
  photoURL: string | null
  emailVerified: boolean
  metadata: { creationTime?: string }
  providerData: Array<{ providerId: string }>
  getIdToken: () => Promise<string>
}

type Listener = (user: FakeUser | null) => void | Promise<void>

const listeners = new Set<Listener>()
let autoGuest = true

export function setAutoGuest(next: boolean) {
  autoGuest = next
}

export function fakeFirebaseUser(overrides: Partial<FakeUser> = {}): FakeUser {
  return {
    uid: 'uid-1',
    email: 'ada@example.com',
    displayName: 'Ada',
    photoURL: null,
    emailVerified: true,
    metadata: { creationTime: 'Thu, 01 Jan 2026 00:00:00 GMT' },
    providerData: [{ providerId: 'password' }],
    getIdToken: async () => 'firebase-id-token',
    ...overrides,
  }
}

export async function emitFirebaseUser(user: FakeUser | null) {
  for (const listener of listeners) await listener(user)
}

export function onIdTokenChanged(auth: unknown, cb: Listener) {
  void auth
  listeners.add(cb)
  if (autoGuest) void cb(null)
  return () => listeners.delete(cb)
}

type AuthCredential = { user: FakeUser }

export const signInWithEmailAndPassword = vi.fn<
  (auth: unknown, email: string, password: string) => Promise<AuthCredential>
>()
export const createUserWithEmailAndPassword = vi.fn<
  (auth: unknown, email: string, password: string) => Promise<AuthCredential>
>()
export const updateProfile = vi.fn<(user: FakeUser, profile: { displayName?: string }) => Promise<void>>()
export const signOut = vi.fn<(auth: unknown) => Promise<void>>()

export function resetFirebaseMocks() {
  listeners.clear()
  autoGuest = true
  signInWithEmailAndPassword.mockReset()
  signInWithEmailAndPassword.mockImplementation(async () => {
    const user = fakeFirebaseUser()
    await emitFirebaseUser(user)
    return { user }
  })
  createUserWithEmailAndPassword.mockReset()
  createUserWithEmailAndPassword.mockImplementation(async (auth: unknown, email: string) => {
    void auth
    const user = fakeFirebaseUser({ email, displayName: null })
    await emitFirebaseUser(user)
    return { user }
  })
  updateProfile.mockReset()
  updateProfile.mockResolvedValue(undefined)
  signOut.mockReset()
  signOut.mockImplementation(async () => {
    await emitFirebaseUser(null)
  })
}

resetFirebaseMocks()
