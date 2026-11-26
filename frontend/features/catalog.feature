Feature: Catalog
  Shoppers can browse products and filter them.

  Scenario: Review count is shown beside the rating
    Given the catalog lists "Air Purifier" with 2 reviews
    When the shopper views the catalog
    Then they see the score "4.5" and the count "(2)"

  Scenario: A rating filter is sent to the search
    Given the catalog lists products
    When the shopper chooses 4 stars and up
    Then the search asks for a minimum rating of 4

  Scenario: An empty catalog explains that nothing matched
    Given the catalog has no products
    When the shopper views the catalog
    Then they see that no products match
