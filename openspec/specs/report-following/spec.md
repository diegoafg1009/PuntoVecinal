# report-following Specification

## Purpose

Defines how a neighbor follows reports (HU-23, PV-32): following automatically the reports they publish or join, «Seguir» and «Dejar de seguir» on the report page, and the API that tells and changes whether the caller follows a report. Following is what decides whose notices a report's news produce.

## Requirements

### Requirement: Publishing or joining follows the report
The neighbor SHALL follow a report automatically when they publish it, mark «También me afecta» on it, or add an aporte to it, whether they have an account or a guest session. Following twice SHALL change nothing. Unmarking «También me afecta» SHALL NOT unfollow. Adding a comment SHALL NOT follow the report by itself.

#### Scenario: Publish
- **WHEN** a neighbor publishes a report
- **THEN** they follow it

#### Scenario: Support
- **WHEN** a neighbor marks «También me afecta» on a report
- **THEN** they follow it

#### Scenario: Aporte
- **WHEN** a neighbor adds an aporte to a report, from «Aportar» or by joining from Reportar
- **THEN** they follow it

#### Scenario: Unmark support
- **GIVEN** a neighbor who follows a report because they marked «También me afecta»
- **WHEN** they unmark it
- **THEN** they still follow it

#### Scenario: Join again after unfollowing
- **GIVEN** a neighbor who unfollowed a report
- **WHEN** they add an aporte to it
- **THEN** they follow it again

### Requirement: The API tells and changes whether the caller follows a report
The report returned by the API SHALL say whether the caller follows it. The API SHALL let a caller with a valid session follow and unfollow a report; doing it twice SHALL change nothing. It SHALL answer 404 for an unknown report and 401 without a valid token. No response SHALL reveal who else follows a report nor how many follow it.

#### Scenario: Follow state in the report
- **GIVEN** a caller who follows a report
- **WHEN** they ask for it
- **THEN** the report says they follow it

#### Scenario: Unfollow
- **GIVEN** a caller who follows a report
- **WHEN** they unfollow it
- **THEN** the API answers 204 and the report says they do not follow it

#### Scenario: Follow
- **GIVEN** a caller who does not follow a report
- **WHEN** they follow it
- **THEN** the API answers 204 and the report says they follow it

#### Scenario: Unknown report
- **WHEN** the caller follows or unfollows a report that does not exist
- **THEN** the API answers 404

#### Scenario: No token
- **WHEN** the request carries no valid token
- **THEN** the API answers 401

### Requirement: The report page offers «Seguir» and «Dejar de seguir»
For a neighbor with an account, the report page SHALL show «Dejar de seguir» when they follow the report and «Seguir» when they do not. Tapping it SHALL change the state and say so in Spanish. A neighbor with a guest session SHALL NOT see the button.

#### Scenario: Unfollow from the page
- **GIVEN** a neighbor with an account who follows a report
- **WHEN** they tap «Dejar de seguir»
- **THEN** the button becomes «Seguir» and a message says they will no longer get its notices
- **AND** later news of that report create no notice for them

#### Scenario: Follow from the page
- **GIVEN** a neighbor with an account who does not follow a report
- **WHEN** they tap «Seguir»
- **THEN** the button becomes «Dejar de seguir» and a message says they will get its notices

#### Scenario: Guest
- **GIVEN** a neighbor with a guest session
- **WHEN** they open a report page
- **THEN** neither «Seguir» nor «Dejar de seguir» is shown

#### Scenario: Change fails
- **WHEN** the follow state cannot be changed
- **THEN** the button keeps its state and a message in Spanish asks to try again
