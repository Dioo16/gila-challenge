Feature: Checkout
  Payment stays pending until the storefront confirms it.
  A customer can only cancel their own order.

  Scenario: Guest cannot checkout
    Given the API is available
    When an anonymous user tries to checkout
    Then the response status should be 401

  Scenario: Checkout stays pending until the client confirms
    Given the API is available
    And a checkout product exists
    And an authenticated customer exists with email "bdd.pay@example.com"
    When the customer checks out the product
    Then the response status should be 200
    And the order status should be "pending"
    And the order email should be "bdd.pay@example.com"
    When the customer confirms the order
    Then the response status should be 200
    And the order status should be "paid"
    When the customer confirms the order
    Then the response status should be 200
    And the order status should be "paid"

  Scenario: Another customer cannot cancel the order
    Given the API is available
    And a checkout product exists
    And an authenticated customer exists with email "bdd.owner@example.com"
    When the customer checks out the product
    And another customer "bdd.other@example.com" cancels the order
    Then the response status should be 403
