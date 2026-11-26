import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { CartProvider } from '../services/cart/cart'
import { product, seedCart } from '../test/fixtures'
import '../test/isolate'
import { AddToCart } from './AddToCart'

function renderAdd(item = product(), variant?: 'stepper' | 'typed') {
  return render(
    <CartProvider>
      <AddToCart product={item} variant={variant} />
    </CartProvider>,
  )
}

describe('AddToCart stepper', () => {
  it('adds one, steps up to stock, and removes the line at one', async () => {
    const user = userEvent.setup({ delay: null })
    renderAdd(product({ stock: 2 }))
    await user.click(screen.getByRole('button', { name: 'Add to cart' }))
    expect(screen.getByText('1 in your cart')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Increase quantity' }))
    expect(screen.getByText('2 in your cart')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Increase quantity' })).toBeDisabled()
    await user.click(screen.getByRole('button', { name: 'Decrease quantity' }))
    await user.click(screen.getByRole('button', { name: 'Decrease quantity' }))
    expect(screen.getByRole('button', { name: 'Add to cart' })).toBeEnabled()
  })

  it('disables adding when the product is out of stock', () => {
    renderAdd(product({ stock: 0 }))
    expect(screen.getByRole('button', { name: 'Add to cart' })).toBeDisabled()
  })
})

describe('AddToCart typed quantity', () => {
  it('adds the typed quantity and then updates it', async () => {
    const user = userEvent.setup({ delay: null })
    renderAdd(product({ stock: 16 }), 'typed')
    const field = screen.getByRole('textbox', { name: 'Quantity' })
    expect(field).toHaveValue('1')
    await user.clear(field)
    await user.type(field, '2')
    await user.click(screen.getByRole('button', { name: 'Add to cart' }))
    expect(screen.getByRole('button', { name: 'Update quantity' })).toBeInTheDocument()
    expect(field).toHaveValue('2')
    await user.clear(field)
    await user.type(field, '4')
    await user.click(screen.getByRole('button', { name: 'Update quantity' }))
    expect(field).toHaveValue('4')
  })

  it('drops leading zeros, restores 1 on blur, and clamps to stock', async () => {
    const user = userEvent.setup({ delay: null })
    renderAdd(product({ stock: 12 }), 'typed')
    const field = screen.getByRole('textbox', { name: 'Quantity' })
    await user.clear(field)
    await user.type(field, '010')
    expect(field).toHaveValue('10')
    await user.clear(field)
    fireEvent.click(screen.getByRole('button', { name: 'Add to cart' }))
    expect(screen.getByRole('button', { name: 'Update quantity' })).toBeInTheDocument()
    await user.clear(field)
    fireEvent.blur(field)
    expect(field).toHaveValue('1')
    await user.clear(field)
    await user.type(field, '99')
    await user.click(screen.getByRole('button', { name: 'Update quantity' }))
    expect(field).toHaveValue('12')
  })

  it('shows the quantity already in the cart', () => {
    seedCart([{ product: product(), quantity: 3 }])
    renderAdd(product(), 'typed')
    expect(screen.getByRole('textbox', { name: 'Quantity' })).toHaveValue('3')
    expect(screen.getByRole('button', { name: 'Update quantity' })).toBeInTheDocument()
  })
})
