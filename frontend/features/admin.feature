Feature: Product admin
  An admin can change the catalog. Product names are shown as text.

  Scenario: Admin creates a product
    Given the admin catalog is empty
    When they create a product named "Desk Lamp"
    Then the catalog shows "Desk Lamp"

  Scenario: A script tag in a product name is shown as text
    Given the catalog has a product named with a script tag
    When they view the admin catalog
    Then the script tag is not rendered
