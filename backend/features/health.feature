Feature: Health endpoints
  Operators need liveness and readiness checks.

  Scenario: Healthz is public
    Given the API is available
    When the client calls healthz
    Then the response status should be 200

  Scenario: Readyz succeeds when database is up
    Given the API is available
    When the client calls readyz
    Then the response status should be 200
