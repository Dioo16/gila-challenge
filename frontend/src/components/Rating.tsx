import type { Review } from '../types'

export function averageRating(reviews: Review[]) {
  if (reviews.length === 0) return 0
  const total = reviews.reduce((sum, review) => sum + review.rating, 0)
  return total / reviews.length
}

export function StarRow({ value }: { value: number }) {
  return (
    <span className="star-row" aria-label={`${value.toFixed(1)} out of 5 stars`}>
      {[0, 1, 2, 3, 4].map((index) => {
        const amount = Math.max(0, Math.min(1, value - index))
        return (
          <span className="star" key={index} aria-hidden>
            <span className="star-base">★</span>
            <span className="star-fill" style={{ width: `${amount * 100}%` }}>
              ★
            </span>
          </span>
        )
      })}
    </span>
  )
}

export function RatingSummary({ reviews }: { reviews: Review[] }) {
  if (reviews.length === 0) return null
  const average = averageRating(reviews)
  const max = Math.max(...[1, 2, 3, 4, 5].map((star) => reviews.filter((review) => review.rating === star).length))

  return (
    <div className="rating-summary">
      <div className="rating-score-block">
        <p className="rating-score">{average.toFixed(1)}</p>
        <StarRow value={average} />
        <p className="rating-count">
          {reviews.length} {reviews.length === 1 ? 'rating' : 'ratings'}
        </p>
      </div>
      <div className="rating-bars">
        {[5, 4, 3, 2, 1].map((star) => {
          const count = reviews.filter((review) => review.rating === star).length
          return (
            <div className="rating-bar-row" key={star}>
              <div className="rating-track">
                <div className="rating-fill" style={{ width: `${(count / max) * 100}%` }} />
              </div>
              <span className="rating-label">
                {star} <span aria-hidden>★</span>
              </span>
            </div>
          )
        })}
      </div>
    </div>
  )
}
