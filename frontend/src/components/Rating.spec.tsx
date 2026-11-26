import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { review } from '../test/fixtures'
import '../test/isolate'
import { RatingSummary, StarRow, averageRating } from './Rating'

describe('ratings', () => {
  it('averages review scores', () => {
    expect(averageRating([])).toBe(0)
    expect(averageRating([review({ rating: 5 }), review({ rating: 4 })])).toBe(4.5)
  })

  it('fills stars from the score', () => {
    const { container } = render(<StarRow value={4.5} />)
    const fills = container.querySelectorAll('.star-fill')
    expect(screen.getByLabelText('4.5 out of 5 stars')).toBeInTheDocument()
    expect(fills[0]).toHaveStyle({ width: '100%' })
    expect(fills[4]).toHaveStyle({ width: '50%' })
  })

  it('summarizes one rating and several ratings', () => {
    const { rerender } = render(<RatingSummary reviews={[review()]} />)
    expect(screen.getByText('1 rating')).toBeInTheDocument()
    rerender(<RatingSummary reviews={[review(), review({ rating: 4 })]} />)
    expect(screen.getByText('2 ratings')).toBeInTheDocument()
    expect(screen.getByText('4.5')).toBeInTheDocument()
  })

  it('renders nothing when there are no reviews', () => {
    const { container } = render(<RatingSummary reviews={[]} />)
    expect(container).toBeEmptyDOMElement()
  })
})
