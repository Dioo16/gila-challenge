Feature: Orders
  Shoppers can see delivery, cancel before arrival, refund a Stripe payment, and rate a product.

  Scenario: A paid Stripe order can be refunded and cancelled before it arrives
    Given a paid Stripe order that arrives in the future
    When they view their orders
    Then they can cancel the order
    And they can refund the payment

  Scenario: Cancel is hidden after the arrival date
    Given a paid Stripe order that already arrived
    When they view their orders
    Then they cannot cancel the order
    And they can still refund the payment

  Scenario: A paid product can be rated
    Given a paid order with an unrated product
    When they rate it 4 stars
    Then the order shows that it was rated

  Scenario: A failed refund stays on the orders page
    Given a paid Stripe order that arrives in the future
    When a refund fails
    Then they still see their orders and the error
