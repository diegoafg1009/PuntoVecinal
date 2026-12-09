# Spec Delta

## MODIFIED Requirements

### Requirement: Guest activity moves to the account
When a neighbor with an anonymous session on this device signs in from that device, everything that session did SHALL become the account's: its reports, its aportes, its comments, its «También me afecta» marks and the reports it follows. Afterwards, the account SHALL be the author of those reports, aportes and comments, and SHALL follow those reports. Public author names SHALL stay as they were.

#### Scenario: Reports move
- **GIVEN** a neighbor published 2 reports as a guest on this device
- **WHEN** they sign in on this device
- **THEN** the account is the author of both reports
- **AND** the reports show the same public author as before

#### Scenario: Comments move
- **GIVEN** a neighbor wrote a comment as «Vecino anónimo» as a guest on this device
- **WHEN** they sign in on this device
- **THEN** the account is the author of the comment
- **AND** the comment still shows «Vecino anónimo»

#### Scenario: Follows move
- **GIVEN** a guest followed 3 reports, one of which the account already follows
- **WHEN** they sign in on this device
- **THEN** the account follows the 3 reports, each once, and gets notices for their later news

#### Scenario: Seen from another device
- **GIVEN** a neighbor's guest reports moved to their account
- **WHEN** they sign in to the account on another device and open one of those reports
- **THEN** the report shows them as its author («También me afecta» marked and not tappable)

#### Scenario: No guest session
- **GIVEN** the neighbor signs in from the welcome screen without having entered as guest
- **WHEN** the sign-in finishes
- **THEN** nothing is moved and they enter the app

#### Scenario: Transfer fails
- **GIVEN** the API cannot be reached when the sign-in finishes
- **WHEN** the neighbor enters the app
- **THEN** they are signed in anyway and see a message in Spanish that their guest reports could not be moved

#### Scenario: Another account signs in on the same device
- **GIVEN** a guest asked for a link to «ana@correo.pe» and did not open it
- **WHEN** within the hour another neighbor signs in on the same device with a different email or with Google
- **THEN** nothing of the guest moves to that other account

### Requirement: The API moves guest activity when a ticket is claimed
The API SHALL let a caller with an account claim a ticket. Claiming SHALL move the ticket's anonymous user's reports, aportes, comments, support and follows to the caller in one transaction, and SHALL mark the ticket as used. It SHALL answer 404 for an unknown, used or expired ticket, 403 for an anonymous caller, and 401 without a valid token. A ticket of the caller's own user id SHALL succeed and change nothing.

#### Scenario: Claim
- **GIVEN** a ticket issued to anonymous user A, who published a report
- **WHEN** a caller with account B claims it
- **THEN** the API answers 204 and B is the author of the report

#### Scenario: Claim moves comments
- **GIVEN** a ticket issued to anonymous user A, who wrote a comment
- **WHEN** a caller with account B claims it
- **THEN** the API answers 204 and B is the author of the comment

#### Scenario: Claim moves follows
- **GIVEN** a ticket issued to anonymous user A, who follows a report that B also follows
- **WHEN** B claims it
- **THEN** the API answers 204 and B follows the report once

#### Scenario: Ticket used twice
- **GIVEN** a ticket that was already claimed
- **WHEN** a caller with an account claims it again
- **THEN** the API answers 404 and nothing moves

#### Scenario: Expired ticket
- **GIVEN** a ticket issued more than one hour ago
- **WHEN** a caller with an account claims it
- **THEN** the API answers 404 and nothing moves

#### Scenario: Anonymous caller claims
- **WHEN** a caller with an anonymous session claims a ticket
- **THEN** the API answers 403 and nothing moves

#### Scenario: Nothing half-moved
- **WHEN** moving fails partway
- **THEN** no report, aporte, comment, support or follow has moved and the ticket can still be claimed

#### Scenario: No user ids revealed
- **WHEN** a ticket is issued or claimed
- **THEN** no response carries the user id of the anonymous session
