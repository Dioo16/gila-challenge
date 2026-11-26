Feature: Storefront authentication
  Shoppers sign in with Firebase before they can buy.

  Scenario: Guest is sent to the login form
    Given a guest opens the shop
    When they open the cart
    Then they see the login form

  Scenario: Wrong password is explained
    Given a guest is on the login form
    When they sign in with an unknown password
    Then they see "Invalid email or password"

  Scenario: Creating an account sends the name to Firebase
    Given a guest is on the create account form
    When they register as "Ada" with email "ada@example.com" and password "secret1"
    Then Firebase receives the display name "Ada"

  Scenario: Signed-in shopper can open their account and log out
    Given a shopper named "Ada" is signed in
    When they open their account
    Then they see the name "Ada"
    When they log out
    Then they see the sign-in link
