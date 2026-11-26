Feature: Cart
  The cart shows quantities, shipping, and the way to pay.

  Scenario: An empty cart sends the shopper back to the catalog
    Given a signed-in shopper with an empty cart
    When they open the cart
    Then they see an empty cart
    And they can continue shopping

  Scenario: Standard shipping is added for a 10 kg product
    Given the cart has one 10 kg product priced 20 dollars
    When they view the cart summary
    Then the shipping cost is "$8.00"
    And the shipping tax is "$0.64"
    And the total is "$28.64"

  Scenario: Express shipping costs more
    Given the cart has one 10 kg product priced 20 dollars
    When they choose 2 business days
    Then the shipping cost is "$24.00"
    And the total is "$45.92"

  Scenario: A leading zero is removed from the cart quantity
    Given the cart has one product
    When they type "010" as the cart quantity
    Then the cart quantity shows "10"
