import { describe, expect, it } from 'vitest'
import { ApiError, ErrorCode, parseApiError } from './errors'

describe('parseApiError', () => {
  it('reads a coded error object', () => {
    const error = parseApiError(409, { error: { code: 'CONFLICT', message: 'already rated' } })
    expect(error).toBeInstanceOf(ApiError)
    expect(error.code).toBe('CONFLICT')
    expect(error.message).toBe('already rated')
    expect(error.status).toBe(409)
  })

  it('defaults a missing code to UNKNOWN', () => {
    expect(parseApiError(400, { error: { code: '', message: 'bad' } }).code).toBe('UNKNOWN')
  })

  it('reads a string error', () => {
    expect(parseApiError(401, { error: 'missing token' })).toMatchObject({
      code: 'UNKNOWN',
      message: 'missing token',
      status: 401,
    })
  })

  it('falls back when the body is empty', () => {
    expect(parseApiError(503, null).message).toBe('Request failed (503)')
  })
})

describe('ErrorCode', () => {
  it('matches the backend codes', () => {
    expect(Object.keys(ErrorCode).sort()).toEqual(
      [
        'CONFLICT',
        'DATABASE_UNAVAILABLE',
        'FORBIDDEN',
        'INSUFFICIENT_STOCK',
        'INTERNAL_ERROR',
        'INVALID_JSON',
        'INVALID_TOKEN',
        'LOGIN_REQUIRED',
        'MISSING_BEARER_TOKEN',
        'NOT_FOUND',
        'ORDER_NOT_FOUND',
        'PRODUCT_NOT_FOUND',
        'SKU_ALREADY_EXISTS',
        'UNAUTHORIZED',
        'VALIDATION_ERROR',
      ].sort(),
    )
    for (const [key, value] of Object.entries(ErrorCode)) expect(value).toBe(key)
  })
})
