# account-login Specification

## Purpose

Defines how a neighbor signs in to an account with an email link or with Google (HU-19, PV-28), how what they did as a guest on the device moves to that account, how the account gets the name it publishes with, and how they sign out.

## Requirements

### Requirement: Sign-in screen
The app SHALL offer the screen «Iniciar sesión» with a back button, the field «Correo», the button «Enviarme un enlace», the separator «o», the button «Continuar con Google» and the note «Sin contraseña: te llega un enlace al correo. Si ya publicaste como invitado en este dispositivo, esos reportes pasan a tu cuenta.». The screen SHALL NOT show any navigation bar.

#### Scenario: Open the screen
- **WHEN** the neighbor opens «Iniciar sesión»
- **THEN** they see «Correo», «Enviarme un enlace», «o», «Continuar con Google» and the note about the link and guest reports
- **AND** no top bar, bottom bar or header is shown

#### Scenario: Go back
- **WHEN** the neighbor taps the back button
- **THEN** the screen they came from is shown again and nothing is sent

### Requirement: Sign in with an email link
When the neighbor writes a valid email and taps «Enviarme un enlace», the app SHALL ask for a sign-in link to be sent to that email, with no password. It SHALL then show that the link was sent to that address and that it must be opened on this device. An email with no account SHALL get a new account when its link is opened.

#### Scenario: Link sent
- **WHEN** the neighbor writes «rosa@correo.com» and taps «Enviarme un enlace»
- **THEN** a sign-in link is sent to «rosa@correo.com»
- **AND** the screen says in Spanish that the link was sent to that address

#### Scenario: Open the link
- **GIVEN** the neighbor asked for a link
- **WHEN** they open it on the same device
- **THEN** they are signed in to the account of that email

#### Scenario: New email
- **GIVEN** no account uses «nuevo@correo.com»
- **WHEN** the neighbor opens the link sent to that address
- **THEN** an account with that email is created and they are signed in to it

#### Scenario: Invalid email
- **WHEN** the neighbor taps «Enviarme un enlace» with an empty or malformed email
- **THEN** nothing is sent and a message in Spanish asks for a valid email

#### Scenario: Sending fails
- **WHEN** the link cannot be requested, for example because of too many attempts or no connection
- **THEN** the screen keeps the email and shows a message in Spanish to try again later

### Requirement: The sign-in email is in Spanish
The email that carries the sign-in link SHALL be in Spanish and name Punto Vecinal. It SHALL have the subject «Tu enlace para entrar a Punto Vecinal», a button «Entrar a Punto Vecinal» with the link, and say that the link works once and expires in one hour. It SHALL also say that whoever did not ask for it can ignore it. This applies both when the email has an account and when the link creates one.

#### Scenario: Existing account
- **GIVEN** an account exists for «rosa@correo.com»
- **WHEN** a link is requested for that email
- **THEN** the email arrives with the subject «Tu enlace para entrar a Punto Vecinal» and the button «Entrar a Punto Vecinal»

#### Scenario: New email
- **GIVEN** no account uses «nuevo@correo.com»
- **WHEN** a link is requested for that email
- **THEN** the email that arrives is the same Spanish email, and opening its link creates the account and signs in

### Requirement: Sign in with Google
When the neighbor taps «Continuar con Google» and authorizes it, the app SHALL sign them in to the account with that Google email. If no account uses that email, it SHALL create one. If they cancel or Google fails, they SHALL return to «Iniciar sesión» with a message in Spanish.

#### Scenario: Existing account
- **GIVEN** an account exists for the neighbor's Google email
- **WHEN** they continue with Google and authorize it
- **THEN** they are signed in to that account

#### Scenario: New account
- **GIVEN** no account uses the neighbor's Google email
- **WHEN** they continue with Google and authorize it
- **THEN** an account with that email is created and they are signed in to it

#### Scenario: Cancelled
- **WHEN** the neighbor cancels the Google authorization
- **THEN** «Iniciar sesión» is shown with a message in Spanish and they are not signed in

### Requirement: The sign-in result is shown
After the neighbor opens the link or returns from Google, the app SHALL finish the sign-in and enter the app. If the link expired, was already used or is not valid, the app SHALL show a message in Spanish with the option to ask for a new link, and SHALL keep the neighbor's previous session, if any.

#### Scenario: Signed in
- **WHEN** the sign-in finishes
- **THEN** the neighbor enters Inicio with their account session

#### Scenario: Expired link
- **GIVEN** the neighbor had an anonymous session on this device
- **WHEN** they open a link that expired
- **THEN** a message in Spanish says the link no longer works and offers to ask for a new one
- **AND** they keep their anonymous session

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

### Requirement: Support is not counted twice after a move
When guest support moves to an account, every report SHALL still count each neighbor once. Where the guest and the account both supported a report, it counts once. Where the account is the author of a report the guest supported, the account counts only as the author. Where the guest is the author of a report the account supported, the account becomes its author and no longer counts as a supporter.

#### Scenario: Both supported
- **GIVEN** a report that affects 5, supported by both the guest session and the account
- **WHEN** the guest's activity moves to the account
- **THEN** the report affects 4 and the account's state is «supporter»

#### Scenario: Guest authored, account supported
- **GIVEN** a report published by the guest session that the account supports, and that affects 3
- **WHEN** the guest's activity moves to the account
- **THEN** the report affects 2 and the account's state is «author»

### Requirement: The API issues a guest transfer ticket
The API SHALL let a caller with an anonymous session ask for a transfer ticket. A ticket is an opaque single-use value that expires after one hour and is tied to that session's user id. A new ticket SHALL replace that session's earlier unused ones. The API SHALL answer 403 to a caller with an account, and 401 without a valid token.

#### Scenario: Anonymous caller
- **WHEN** a caller with an anonymous session asks for a ticket
- **THEN** the API answers 201 with a ticket and its expiry time

#### Scenario: Caller with an account
- **WHEN** a caller with an account asks for a ticket
- **THEN** the API answers 403 and issues nothing

#### Scenario: A newer ticket replaces an older one
- **GIVEN** an anonymous caller asked for a ticket and then for another one
- **WHEN** an account claims the first ticket
- **THEN** the API answers 404 and nothing moves, while the second ticket can still be claimed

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

### Requirement: An account gets a name once
After signing in, if the account has no name, the app SHALL ask once «¿Cómo quieres aparecer?». The name has 1 to 40 characters, trimmed. The app SHALL save it on the account before entering the app. An account created with Google SHALL start with the name Google provides, cut to 40 characters, and SHALL NOT be asked.

#### Scenario: Email account without a name
- **GIVEN** the neighbor signed in with an email account that has no name
- **WHEN** the sign-in finishes
- **THEN** they are asked «¿Cómo quieres aparecer?»
- **AND** after saving «Rosa», they enter the app and their account name is «Rosa»

#### Scenario: Blank name
- **WHEN** the neighbor tries to save a name that is empty or only spaces
- **THEN** nothing is saved and a message in Spanish asks for the name

#### Scenario: Google account
- **GIVEN** the neighbor signed in with Google as «Diego André»
- **WHEN** the sign-in finishes
- **THEN** they are not asked for a name and their account name is «Diego André»

#### Scenario: Next sign-in
- **GIVEN** the account already has a name
- **WHEN** the neighbor signs in again on any device
- **THEN** they are not asked for a name

### Requirement: Signing out returns to the welcome screen
When a neighbor with an account chooses «Cerrar sesión», the app SHALL end their session on this device. It SHALL forget the data it kept for that session, including the report draft, and SHALL show the welcome screen without any session. The neighbor SHALL be able to continue as a guest from there.

#### Scenario: Sign out
- **GIVEN** a neighbor signed in with an account
- **WHEN** they choose «Cerrar sesión»
- **THEN** the welcome screen is shown with «Comenzar» and «Ya tengo una cuenta»
- **AND** the device keeps no session

#### Scenario: Draft forgotten
- **GIVEN** a neighbor with an account has a report draft in progress
- **WHEN** they sign out
- **THEN** the draft is gone and a later guest does not see it

#### Scenario: Reopen after signing out
- **GIVEN** a neighbor signed out
- **WHEN** they reopen the app
- **THEN** the welcome screen is shown
