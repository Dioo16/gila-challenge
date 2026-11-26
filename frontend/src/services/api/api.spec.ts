import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  cancelOrder,
  checkout,
  confirmOrder,
  createProduct,
  deleteProduct,
  displayProductName,
  formatMoney,
  getCategories,
  getPaymentConfig,
  getProduct,
  listOrders,
  me,
  rateOrder,
  request,
  refundOrder,
  searchProducts,
  updateProduct,
} from './api'
import { ApiError } from '../../commons/errors'
import '../../test/isolate'
import { setStoredToken } from '../token/token'
import { product } from '../../test/fixtures'

function jsonResponse(status: number, body: unknown) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

describe('formatMoney', () => {
  it('formats USD amounts', () => {
    expect(formatMoney(19.99)).toBe('$19.99')
    expect(formatMoney(1000)).toBe('$1,000.00')
  })
})

describe('displayProductName', () => {
  it('strips html tags from unsafe product names', () => {
    expect(displayProductName("<script>alert('xss')</script>")).toBe("alert('xss')")
    expect(displayProductName('<b><script>x</script></b>')).toBe('x')
  })

  it('keeps normal names', () => {
    expect(displayProductName('Running Shoes')).toBe('Running Shoes')
  })

  it('falls back when empty after sanitize', () => {
    expect(displayProductName('<script></script>')).toBe('Untitled product')
    expect(displayProductName('   ')).toBe('Untitled product')
  })
})

describe('api requests', () => {
  const fetchMock = vi.fn<(input: string | URL | Request, init?: RequestInit) => Promise<Response>>()

  beforeEach(() => {
    fetchMock.mockReset()
    vi.stubGlobal('fetch', fetchMock)
    setStoredToken('abc')
  })

  it('sends the bearer token and parses a profile', async () => {
    fetchMock.mockResolvedValue(jsonResponse(200, { id: 'u1', email: 'a@b.c', name: 'Ada', role: 'customer' }))
    await expect(me()).resolves.toMatchObject({ email: 'a@b.c' })
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url.endsWith('/api/auth/me')).toBe(true)
    expect(new Headers(init.headers).get('Authorization')).toBe('Bearer abc')
  })

  it('omits the authorization header when no token is stored', async () => {
    localStorage.removeItem('marketforge.token')
    fetchMock.mockResolvedValue(jsonResponse(200, { categories: ['Books'] }))
    await getCategories()
    const init = fetchMock.mock.calls[0][1] as RequestInit
    expect(new Headers(init.headers).get('Authorization')).toBeNull()
  })

  it('searches, reads, writes, and deletes products', async () => {
    const item = product()
    fetchMock.mockImplementation(async () =>
      jsonResponse(200, { items: [item], total: 1, page: 1, limit: 12, total_pages: 1 }),
    )
    const params = new URLSearchParams({ q: 'air' })
    await searchProducts(params)
    expect(String(fetchMock.mock.calls[0][0])).toContain('/api/products?q=air')

    fetchMock.mockImplementation(async () => jsonResponse(200, item))
    await getProduct('p1')
    expect(String(fetchMock.mock.calls[1][0]).endsWith('/api/products/p1')).toBe(true)

    await createProduct({
      sku: 'AP-002',
      name: 'Air Purifier',
      description: '',
      category: 'Home',
      price: 10,
      stock: 1,
      weight_kg: 1,
    })
    expect((fetchMock.mock.calls[2][1] as RequestInit).method).toBe('POST')

    await updateProduct('p1', {
      sku: 'AP-002',
      name: 'Air Purifier',
      description: '',
      category: 'Home',
      price: 11,
      stock: 1,
      weight_kg: 1,
    })
    expect((fetchMock.mock.calls[3][1] as RequestInit).method).toBe('PUT')
    expect(String(fetchMock.mock.calls[3][0]).endsWith('/api/products/p1')).toBe(true)
  })

  it('treats a 204 delete as an empty success', async () => {
    fetchMock.mockResolvedValue(new Response(null, { status: 204 }))
    await expect(deleteProduct('p1')).resolves.toBeUndefined()
    expect((fetchMock.mock.calls[0][1] as RequestInit).method).toBe('DELETE')
  })

  it('sends checkout with the address, delivery days, and idempotency key', async () => {
    fetchMock.mockResolvedValue(jsonResponse(200, { provider: 'stripe', order: { id: 'o1' } }))
    const address = { line1: '1 Main St', city: 'Austin', region: 'TX', postal_code: '78701', country: 'US' }
    await checkout([{ product_id: 'p1', quantity: 2 }], 'ada@example.com', 'idem-1', address, 5)
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url.endsWith('/api/checkout')).toBe(true)
    expect(new Headers(init.headers).get('Idempotency-Key')).toBe('idem-1')
    expect(JSON.parse(String(init.body))).toEqual({
      items: [{ product_id: 'p1', quantity: 2 }],
      customer_email: 'ada@example.com',
      idempotency_key: 'idem-1',
      delivery_days: 5,
      address,
    })
  })

  it('calls order confirm, list, cancel, refund, and rate', async () => {
    fetchMock.mockImplementation(async () => jsonResponse(200, { id: 'o1', status: 'paid' }))
    await confirmOrder('o1')
    await listOrders()
    await cancelOrder('o1')
    await refundOrder('o1')
    await rateOrder('o1', 'p1', 4, 'Nice')
    await getPaymentConfig()
    const urls = fetchMock.mock.calls.map((call) => String(call[0]))
    expect(urls.some((url) => url.endsWith('/api/orders/o1/confirm'))).toBe(true)
    expect(urls.some((url) => url.endsWith('/api/orders'))).toBe(true)
    expect(urls.some((url) => url.endsWith('/api/orders/o1/cancel'))).toBe(true)
    expect(urls.some((url) => url.endsWith('/api/orders/o1/refund'))).toBe(true)
    expect(urls.some((url) => url.endsWith('/api/orders/o1/rate'))).toBe(true)
    expect(urls.some((url) => url.endsWith('/api/checkout/config'))).toBe(true)
    const rateCall = fetchMock.mock.calls.find((call) => String(call[0]).endsWith('/rate'))
    const rateInit = rateCall?.[1] as RequestInit | undefined
    expect(rateInit).toBeDefined()
    expect(JSON.parse(String(rateInit?.body))).toEqual({
      product_id: 'p1',
      rating: 4,
      comment: 'Nice',
    })
  })

  it('throws the API error body', async () => {
    fetchMock.mockImplementation(async () =>
      jsonResponse(400, { error: { code: 'VALIDATION_ERROR', message: 'a complete delivery address is required' } }),
    )
    await expect(me()).rejects.toBeInstanceOf(ApiError)
    await expect(me()).rejects.toMatchObject({
      code: 'VALIDATION_ERROR',
      message: 'a complete delivery address is required',
      status: 400,
    })
  })

  it('leaves the content type unset for a form body', async () => {
    fetchMock.mockResolvedValue(jsonResponse(200, { ok: true }))
    const body = new FormData()
    body.set('file', 'a')
    await request('/api/upload', { method: 'POST', body })
    const init = fetchMock.mock.calls[0][1] as RequestInit
    expect(new Headers(init.headers).get('Content-Type')).toBeNull()
  })

  it('uses a generic message when the body is not json', async () => {
    fetchMock.mockResolvedValue(new Response('nope', { status: 500 }))
    await expect(me()).rejects.toMatchObject({ code: 'UNKNOWN', message: 'Request failed (500)', status: 500 })
  })
})
