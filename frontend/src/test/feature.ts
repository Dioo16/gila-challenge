import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { cleanup } from '@testing-library/react'
import { vi } from 'vitest'
import { resetBrowser } from './reset'

export function featurePath(from: string, name: string) {
  return resolve(dirname(fileURLToPath(from)), '../../features', name)
}

export function finishScenarios(register: (fn: () => void) => void) {
  register(() => {
    cleanup()
    vi.restoreAllMocks()
    resetBrowser()
  })
}
