Feature: Product page
  The product page shows the item and sends the shopper to the cart.

  Scenario: Go to cart opens the cart
    Given "Air Purifier" is available
    When they open the product
    And the shopper is signed in
    And they choose Go to cart
    Then they see the shopping cart

  Scenario: The quantity field drops a leading zero
    Given "Air Purifier" is available
    When they open the product
    And they type "010" as the quantity
    Then the quantity field shows "10"

  Scenario: A script tag in the product name is not rendered
    Given a product name contains a script tag
    When the storefront displays the product name
    Then the script tag is not rendered
