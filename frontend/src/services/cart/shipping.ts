export function quoteShipping(weightKg: number, days: number) {
  const base = days === 2 ? 12 : 4
  const perKg = days === 2 ? 1.2 : 0.4
  const shipping = Math.round((base + perKg * weightKg) * 100) / 100
  const shippingTax = Math.round(shipping * 0.08 * 100) / 100
  return { shipping, shippingTax }
}

export function addBusinessDays(days: number) {
  const date = new Date()
  let added = 0
  while (added < days) {
    date.setDate(date.getDate() + 1)
    const weekday = date.getDay()
    if (weekday !== 0 && weekday !== 6) added += 1
  }
  return date
}
