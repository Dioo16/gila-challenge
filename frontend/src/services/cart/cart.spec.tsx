import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { CartProvider, useCart } from './cart'
import { product, readCart, seedCart } from '../../test/fixtures'
import '../../test/isolate'

function CartProbe() {
  const cart = useCart()
  return (
    <div>
      <p>count:{cart.itemCount}</p>
      <p>subtotal:{cart.subtotal}</p>
      <p>lines:{cart.items.map((item) => `${item.product.id}:${item.quantity}`).join(',')}</p>
      <button type="button" onClick={() => cart.addItem(product({ id: 'p1', price: 10, stock: 5 }), 2)}>
        add first
      </button>
      <button type="button" onClick={() => cart.addItem(product({ id: 'p1', price: 10, stock: 5 }), 4)}>
        add more
      </button>
      <button type="button" onClick={() => cart.addItem(product({ id: 'p2', price: 5, stock: 3, name: 'Lamp' }), 1)}>
        add second
      </button>
      <button type="button" onClick={() => cart.setQuantity('p1', 99)}>
        clamp
      </button>
      <button type="button" onClick={() => cart.setQuantity('p1', 0)}>
        floor
      </button>
      <button type="button" onClick={() => cart.removeItem('p1')}>
        remove
      </button>
      <button type="button" onClick={() => cart.clear()}>
        clear
      </button>
    </div>
  )
}

function renderCart() {
  return render(
    <CartProvider>
      <CartProbe />
    </CartProvider>,
  )
}

describe('cart', () => {
  it('adds quantities, clamps to stock, and sums the lines', async () => {
    const user = userEvent.setup({ delay: null })
    renderCart()
    await user.click(screen.getByRole('button', { name: 'add first' }))
    await user.click(screen.getByRole('button', { name: 'add more' }))
    await user.click(screen.getByRole('button', { name: 'add second' }))
    expect(screen.getByText('count:6')).toBeInTheDocument()
    expect(screen.getByText('subtotal:55')).toBeInTheDocument()
    expect(screen.getByText('lines:p1:5,p2:1')).toBeInTheDocument()
    expect(readCart()).toHaveLength(2)
  })

  it('keeps a quantity of at least 1, removes a line, and clears the cart', async () => {
    const user = userEvent.setup({ delay: null })
    renderCart()
    await user.click(screen.getByRole('button', { name: 'add first' }))
    await user.click(screen.getByRole('button', { name: 'floor' }))
    expect(screen.getByText('lines:p1:1')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'clamp' }))
    expect(screen.getByText('lines:p1:5')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'remove' }))
    expect(screen.getByText('count:0')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'add first' }))
    await user.click(screen.getByRole('button', { name: 'clear' }))
    expect(screen.getByText('lines:')).toBeInTheDocument()
    expect(readCart()).toEqual([])
  })

  it('restores a saved cart and ignores corrupt storage', () => {
    seedCart([{ product: product({ price: 3, stock: 4 }), quantity: 2 }])
    renderCart()
    expect(screen.getByText('count:2')).toBeInTheDocument()
    expect(screen.getByText('subtotal:6')).toBeInTheDocument()

    localStorage.setItem('ecommerce.cart.v1', '{"no":"array"}')
    renderCart()
    expect(screen.getAllByText('count:0').length).toBeGreaterThan(0)

    localStorage.setItem('ecommerce.cart.v1', '{')
    renderCart()
    expect(screen.getAllByText('count:0').length).toBeGreaterThan(0)
  })

  it('drops a stored line that has no price or stock', () => {
    localStorage.setItem(
      'ecommerce.cart.v1',
      JSON.stringify([
        null,
        { product: { id: 'bad' }, quantity: 1 },
        { product: product({ id: 'p9', price: 3, stock: 4 }), quantity: 2 },
        { product: { id: 'zero', price: 1, stock: 1 }, quantity: 0 },
      ]),
    )
    renderCart()
    expect(screen.getByText('lines:p9:2')).toBeInTheDocument()
    expect(screen.getByText('count:2')).toBeInTheDocument()
  })

  it('requires a provider', () => {
    function Bare() {
      useCart()
      return null
    }
    expect(() => render(<Bare />)).toThrow(/CartProvider/)
  })
})
