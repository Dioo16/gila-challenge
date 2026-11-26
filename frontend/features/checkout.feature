Feature: Checkout
  Paying requires a delivery address. The cart stays until Stripe confirms payment.

  Scenario: Checkout requires a delivery address
    Given the cart has one product ready to buy
    When they place the order without an address
    Then the order is not sent

  Scenario: A fake payment clears the cart
    Given the cart has one product ready to buy
    When they enter a delivery address and place the order
    Then the cart is cleared
    And they see the order confirmation

  Scenario: Stripe keeps the cart until payment
    Given Stripe is the payment provider
    And the cart has one product ready to buy
    When they enter a delivery address and pay
    Then the cart still has the product

  Scenario: A paid order clears the cart on return
    Given a paid order is waiting to be confirmed
    When the shopper returns from checkout
    Then the cart is empty

  Scenario: Cancelling checkout releases the order
    Given a checkout was cancelled
    When the shopper returns to the cancel page
    Then the order is marked cancelled
