# account-linking Specification

## Purpose

Defines how a neighbor without an account saves their guest session as an account by confirming an email, with no password, so they keep what they published when they change phones or clear the browser (HU-21, PV-30).

## Requirements

### Requirement: A guest asks to save the account with an email
When a guest writes a valid email in «Guarda tu cuenta» and taps «Enviar enlace», the app SHALL ask for a confirmation link for that email, with no password. It SHALL then say that the link was sent to that address. While the request is in progress, «Enviar enlace» SHALL be disabled.

#### Scenario: Link sent
- **GIVEN** a neighbor with a guest session
- **WHEN** they write «rosa@correo.com» and tap «Enviar enlace»
- **THEN** a confirmation link is sent to «rosa@correo.com»
- **AND** the card says in Spanish that the link was sent to that address

#### Scenario: Invalid email
- **WHEN** the guest taps «Enviar enlace» with an empty or malformed email
- **THEN** nothing is sent and a message in Spanish asks for a valid email

#### Scenario: Sending fails
- **WHEN** the link cannot be requested, for example because of too many attempts or no connection
- **THEN** the card keeps the email and shows a message in Spanish to try again later

### Requirement: Opening the link saves the guest session as an account
Opening the confirmation link SHALL turn the guest's session into an account with that email, keeping the same neighbor: everything they published, joined or marked before SHALL stay theirs with nothing moved. The neighbor SHALL then enter the app with the account session, and the app SHALL ask for a name once when the account has none, as `account-login` defines.

#### Scenario: Link opened on the same device
- **GIVEN** a guest who published 2 reports asked to save the account with «rosa@correo.com»
- **WHEN** they open the link on the same device
- **THEN** they are signed in to an account with «rosa@correo.com»
- **AND** «Mis reportes» still shows the 2 reports

#### Scenario: Sign in later on another device
- **GIVEN** a guest saved the account with «rosa@correo.com»
- **WHEN** they sign in with that email on another device
- **THEN** everything they published before is still theirs

#### Scenario: Name saved as a guest
- **GIVEN** a guest saved the name «Rosa, del Jr. 3» in Perfil and then saved the account
- **WHEN** the link is opened
- **THEN** they are not asked for a name and the account name is «Rosa, del Jr. 3»

#### Scenario: No name saved
- **GIVEN** a guest who never saved a name saved the account
- **WHEN** the link is opened
- **THEN** they are asked «¿Cómo quieres aparecer?» before entering the app

#### Scenario: Expired link
- **WHEN** the guest opens a confirmation link that expired, was already used or is not valid
- **THEN** a message in Spanish says the link no longer works
- **AND** they keep their guest session

### Requirement: An email that already has an account is not linked
When the email already belongs to an account, the app SHALL NOT link it to the guest session. It SHALL say in Spanish that the email already has an account and SHALL offer «Iniciar sesión», which opens the sign-in screen with that email filled in. Signing in from there SHALL move the guest's activity to that account as `account-login` defines.

#### Scenario: Email in use
- **GIVEN** an account exists for «diego@correo.com»
- **WHEN** a guest asks to save their account with «diego@correo.com»
- **THEN** no link is sent to save the account
- **AND** the card says the email already has an account and offers «Iniciar sesión»

#### Scenario: Sign in from the message
- **GIVEN** the card says «diego@correo.com» already has an account
- **WHEN** the guest taps «Iniciar sesión»
- **THEN** the sign-in screen opens with «diego@correo.com» in «Correo»

### Requirement: The confirmation email is in Spanish
The email that carries the confirmation link SHALL be in Spanish and name Punto Vecinal. It SHALL have the subject «Guarda tu cuenta de Punto Vecinal», a button «Guardar mi cuenta» with the link, say that the link works once and expires in one hour, and say that whoever did not ask for it can ignore it.

#### Scenario: Email received
- **WHEN** a guest asks to save the account with «rosa@correo.com»
- **THEN** the email that arrives has the subject «Guarda tu cuenta de Punto Vecinal» and the button «Guardar mi cuenta»
