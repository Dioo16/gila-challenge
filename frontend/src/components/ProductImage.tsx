import { useState } from 'react'
import { displayProductName } from '../services/api/api'
import type { Product } from '../types'

type Variant = 'card' | 'large' | 'small'

export function ProductImage({ product, variant = 'card' }: { product: Product; variant?: Variant }) {
  const [failed, setFailed] = useState(false)
  const letter = (product.category || '?').slice(0, 1)
  const placeholder =
    variant === 'large' ? 'product-placeholder large' : variant === 'small' ? 'product-placeholder small' : 'product-placeholder'

  if (!product.image_url || failed) {
    return <div className={placeholder}>{letter}</div>
  }

  const photo = variant === 'large' ? 'product-photo large' : variant === 'small' ? 'product-photo small' : 'product-photo'
  return (
    <img
      className={photo}
      src={product.image_url}
      alt={variant === 'card' ? '' : displayProductName(product.name)}
      onError={() => setFailed(true)}
    />
  )
}
