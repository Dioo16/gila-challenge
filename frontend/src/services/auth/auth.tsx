import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import {
  createUserWithEmailAndPassword,
  onIdTokenChanged,
  signInWithEmailAndPassword,
  signOut,
  updateProfile,
} from 'firebase/auth'
import { me as fetchMe } from '../api/api'
import { firebaseAuth } from './firebase'
import { clearStoredToken, setStoredToken } from '../token/token'
import type { User } from '../../types'

export type FirebaseAccount = {
  uid: string
  name: string
  email: string
  photoURL: string
  emailVerified: boolean
  createdAt: string
  provider: string
}

type AuthContextValue = {
  user: User | null
  account: FirebaseAccount | null
  token: string | null
  loading: boolean
  login: (email: string, password: string) => Promise<void>
  register: (name: string, email: string, password: string) => Promise<void>
  logout: () => void
  isAdmin: boolean
}

const AuthContext = createContext<AuthContextValue | null>(null)

function profileFromFirebase(
  uid: string,
  email: string,
  name: string,
  apiUser: User | null,
): User {
  return {
    id: apiUser?.id || uid,
    email: apiUser?.email || email,
    name: name || apiUser?.name || email || 'Account',
    role: apiUser?.role === 'admin' ? 'admin' : 'customer',
    created_at: apiUser?.created_at || '',
    updated_at: apiUser?.updated_at || '',
  }
}

export function authErrorMessage(err: unknown): string {
  const code = err && typeof err === 'object' && 'code' in err ? String((err as { code: string }).code) : ''
  switch (code) {
    case 'auth/email-already-in-use':
      return 'An account with this email already exists'
    case 'auth/invalid-credential':
    case 'auth/wrong-password':
    case 'auth/user-not-found':
      return 'Invalid email or password'
    case 'auth/weak-password':
      return 'Password must be at least 6 characters'
    case 'auth/invalid-email':
      return 'Email is invalid'
    case 'auth/operation-not-allowed':
      return 'Email and password sign-in is disabled in the Firebase project'
    case 'auth/configuration-not-found':
      return 'Firebase Authentication is not set up for this project. In the Firebase console, open Authentication and enable Email/Password.'
    default:
      return err instanceof Error ? err.message : 'Authentication failed'
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [token, setToken] = useState<string | null>(null)
  const [user, setUser] = useState<User | null>(null)
  const [account, setAccount] = useState<FirebaseAccount | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    return onIdTokenChanged(firebaseAuth, async (fbUser) => {
      if (!fbUser) {
        clearStoredToken()
        setToken(null)
        setUser(null)
        setAccount(null)
        setLoading(false)
        return
      }
      try {
        const idToken = await fbUser.getIdToken()
        setStoredToken(idToken)
        setToken(idToken)
        const apiUser = await fetchMe().catch(() => null)
        setUser(
          profileFromFirebase(
            fbUser.uid,
            fbUser.email ?? '',
            fbUser.displayName ?? '',
            apiUser,
          ),
        )
        setAccount({
          uid: fbUser.uid,
          name: fbUser.displayName ?? '',
          email: fbUser.email ?? '',
          photoURL: fbUser.photoURL ?? '',
          emailVerified: fbUser.emailVerified,
          createdAt: fbUser.metadata.creationTime ?? '',
          provider: fbUser.providerData[0]?.providerId ?? 'firebase',
        })
      } catch {
        clearStoredToken()
        setToken(null)
        setUser(null)
        setAccount(null)
      } finally {
        setLoading(false)
      }
    })
  }, [])

  const value = useMemo<AuthContextValue>(() => {
    return {
      user,
      account,
      token,
      loading,
      isAdmin: user?.role === 'admin',
      login: async (email, password) => {
        await signInWithEmailAndPassword(firebaseAuth, email.trim(), password)
      },
      register: async (name, email, password) => {
        const cred = await createUserWithEmailAndPassword(firebaseAuth, email.trim(), password)
        const trimmed = name.trim()
        if (trimmed) await updateProfile(cred.user, { displayName: trimmed })
      },
      logout: () => {
        void signOut(firebaseAuth)
        clearStoredToken()
        setToken(null)
        setUser(null)
        setAccount(null)
      },
    }
  }, [user, account, token, loading])

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
