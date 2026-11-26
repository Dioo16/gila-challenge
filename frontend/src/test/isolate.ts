import { cleanup } from '@testing-library/react'
import { afterEach, beforeEach, vi } from 'vitest'
import { resetBrowser } from './reset'

beforeEach(() => {
  resetBrowser()
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  resetBrowser()
})
