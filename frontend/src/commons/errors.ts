export type ApiErrorPayload = {
  code: string
  message: string
}

export type ApiErrorBody = {
  error: ApiErrorPayload | string
}

export class ApiError extends Error {
  readonly code: string
  readonly status: number

  constructor(code: string, message: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
  }
}

export function parseApiError(status: number, data: unknown): ApiError {
  const body = data as ApiErrorBody | null
  if (body?.error && typeof body.error === 'object' && body.error.message) {
    return new ApiError(body.error.code || 'UNKNOWN', body.error.message, status)
  }
  if (typeof body?.error === 'string') {
    return new ApiError('UNKNOWN', body.error, status)
  }
  return new ApiError('UNKNOWN', `Request failed (${status})`, status)
}

export const ErrorCode = {
  UNAUTHORIZED: 'UNAUTHORIZED',
  FORBIDDEN: 'FORBIDDEN',
  INVALID_JSON: 'INVALID_JSON',
  VALIDATION_ERROR: 'VALIDATION_ERROR',
  NOT_FOUND: 'NOT_FOUND',
  CONFLICT: 'CONFLICT',
  INSUFFICIENT_STOCK: 'INSUFFICIENT_STOCK',
  DATABASE_UNAVAILABLE: 'DATABASE_UNAVAILABLE',
  INTERNAL_ERROR: 'INTERNAL_ERROR',
  MISSING_BEARER_TOKEN: 'MISSING_BEARER_TOKEN',
  INVALID_TOKEN: 'INVALID_TOKEN',
  LOGIN_REQUIRED: 'LOGIN_REQUIRED',
  PRODUCT_NOT_FOUND: 'PRODUCT_NOT_FOUND',
  ORDER_NOT_FOUND: 'ORDER_NOT_FOUND',
  SKU_ALREADY_EXISTS: 'SKU_ALREADY_EXISTS',
} as const
