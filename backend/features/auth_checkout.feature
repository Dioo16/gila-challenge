Feature: Authenticated checkout
  Customers must present a valid token before purchasing products.

  Scenario: Guest cannot checkout
    Given the API is available
    When an anonymous user tries to checkout
    Then the response status should be 401

  Scenario: Valid token can be verified
    Given the API is available
    And an authenticated customer exists with email "bdd.user@example.com"
    When the client verifies the current token
    Then the response status should be 200
    And the response email should be "bdd.user@example.com"

  Scenario: Authenticated user can fetch profile
    Given the API is available
    And an authenticated customer exists with email "bdd.profile@example.com"
    When the user requests their profile
    Then the response status should be 200
    And the response email should be "bdd.profile@example.com"
