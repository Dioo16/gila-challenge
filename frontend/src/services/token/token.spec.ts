import { describe, expect, it } from 'vitest'
import '../../test/isolate'
import { TOKEN_KEY, clearStoredToken, getStoredToken, setStoredToken } from './token'

describe('stored token', () => {
  it('uses the marketforge token key', () => {
    expect(TOKEN_KEY).toBe('marketforge.token')
  })

  it('stores, reads, and clears the token', () => {
    expect(getStoredToken()).toBeNull()
    setStoredToken('abc')
    expect(getStoredToken()).toBe('abc')
    clearStoredToken()
    expect(getStoredToken()).toBeNull()
  })
})
