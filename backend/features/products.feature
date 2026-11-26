Feature: Product catalog
  Shoppers can browse products and admins can manage them.

  Scenario: Public product list is available
    Given the API is available
    And a product exists with sku "BDD-001" and name "BDD Widget"
    When the client lists products
    Then the response status should be 200
    And the product list should include sku "BDD-001"

  Scenario: Customer cannot create products
    Given the API is available
    And an authenticated customer exists with email "bdd.customer@example.com"
    When the authenticated user tries to create a product with sku "NOPE-1"
    Then the response status should be 403

  Scenario: Admin can create products
    Given the API is available
    And an authenticated admin exists with email "bdd.admin@example.com" and password "Password123!"
    When the admin creates a product with sku "ADM-001" and name "Admin Item"
    Then the response status should be 201
