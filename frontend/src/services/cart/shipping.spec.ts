import { describe, expect, it } from 'vitest'
import { quoteShipping } from './shipping'

describe('quoteShipping', () => {
  it('matches the API quote for a 10 kg shipment', () => {
    expect(quoteShipping(10, 5)).toEqual({ shipping: 8, shippingTax: 0.64 })
    expect(quoteShipping(10, 2)).toEqual({ shipping: 24, shippingTax: 1.92 })
  })
})
