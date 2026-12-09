# Spec Delta

## MODIFIED Requirements

### Requirement: Guest activity moves to the account
When a neighbor with an anonymous session on this device signs in from that device, everything that session did SHALL become the account's: its reports, its aportes, its comments and its «También me afecta» marks. Afterwards, the account SHALL be the author of those reports, aportes and comments. Public author names SHALL stay as they were.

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

## ADDED Requirements

### Requirement: Only the sign-in started from the guest session moves its activity
A guest's activity SHALL move only to the account of the sign-in started from that guest session: the account of the email the link was sent to, or the account that comes back from the Google sign-in started there. Any other sign-in on the same device SHALL move nothing of that guest.

#### Scenario: Email link opened
- **GIVEN** a guest asked for a link to «ana@correo.pe» on this device
- **WHEN** they open that link on this device
- **THEN** the guest's activity moves to the account of «ana@correo.pe»

#### Scenario: Google sign-in
- **GIVEN** a guest started «Continuar con Google» on this device
- **WHEN** they come back signed in to a Google account
- **THEN** the guest's activity moves to that account

#### Scenario: Another sign-in on the same device
- **GIVEN** a guest asked for a link to «ana@correo.pe» and did not open it
- **WHEN** another neighbor signs in on the same device with a different email
- **THEN** nothing of the guest moves to that other account
