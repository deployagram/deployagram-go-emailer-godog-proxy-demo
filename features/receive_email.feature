Feature: Receive an email
  The Emailer accepts an email request and logs it.

  Scenario: accepts an email request
    Given the Emailer is running
    When an email is posted with the subject "Test email subject in here"
    Then the response is 204
    And the response is JSON

  Scenario: rejects an email that is not valid JSON
    Given the Emailer is running
    When malformed JSON is posted
    Then the response is 400

  Scenario: rejects an email request that is not a POST
    Given the Emailer is running
    When the email path is requested with GET
    Then the response is 405
