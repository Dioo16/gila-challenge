import { resetApiMocks } from './api-mock'
import { resetFirebaseMocks } from './firebase-mock'

export function resetBrowser() {
  localStorage.clear()
  resetApiMocks()
  resetFirebaseMocks()
  window.history.pushState({}, '', '/')
}
