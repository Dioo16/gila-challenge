import { getAnalytics, isSupported } from 'firebase/analytics'
import { describe, expect, it, vi } from 'vitest'
import { enableAnalytics } from './firebase'

describe('enableAnalytics', () => {
  it('starts analytics only when the browser supports it', async () => {
    vi.mocked(isSupported).mockResolvedValueOnce(true)
    enableAnalytics()
    await vi.waitFor(() => expect(getAnalytics).toHaveBeenCalled())

    vi.mocked(getAnalytics).mockClear()
    vi.mocked(isSupported).mockResolvedValueOnce(false)
    enableAnalytics()
    await Promise.resolve()
    expect(getAnalytics).not.toHaveBeenCalled()
  })

  it('skips analytics when there is no window', () => {
    vi.stubGlobal('window', undefined)
    enableAnalytics()
    expect(getAnalytics).not.toHaveBeenCalled()
    vi.unstubAllGlobals()
  })
})
