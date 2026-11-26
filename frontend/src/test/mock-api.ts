import { apiMock } from './api-mock'

export async function withApiMock<T extends object>(actual: T) {
  return { ...actual, ...apiMock }
}
