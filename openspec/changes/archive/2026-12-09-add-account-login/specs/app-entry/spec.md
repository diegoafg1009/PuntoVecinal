# Spec Delta

## ADDED Requirements

### Requirement: «Ya tengo una cuenta» opens the sign-in screen
The app SHALL open the sign-in screen when the neighbor taps «Ya tengo una cuenta» on the welcome screen. The sign-in screen and the screen that finishes a sign-in SHALL be reachable without a session.

#### Scenario: Tap Ya tengo una cuenta
- **WHEN** the neighbor taps «Ya tengo una cuenta»
- **THEN** the screen «Iniciar sesión» opens and «Próximamente» is not shown

#### Scenario: Back to welcome
- **GIVEN** the neighbor opened «Iniciar sesión» from the welcome screen without a session
- **WHEN** they go back
- **THEN** the welcome screen is shown and no session was created

### Requirement: A signed-in neighbor does not see the sign-in screen
The app SHALL send a neighbor who has an account session to Inicio when they open the welcome screen or the sign-in screen. A neighbor with an anonymous session SHALL still be able to open the sign-in screen.

#### Scenario: Account session opens sign-in
- **GIVEN** a neighbor signed in with an account
- **WHEN** they open the sign-in screen's address
- **THEN** Inicio is shown

#### Scenario: Guest opens sign-in
- **GIVEN** a neighbor with an anonymous session
- **WHEN** they open the sign-in screen
- **THEN** the sign-in screen is shown

## MODIFIED Requirements

### Requirement: Returning visits skip the welcome screen
The app SHALL enter directly, without showing the welcome screen, when the neighbor reopens the app on a device that keeps a session, anonymous or with an account.

#### Scenario: Reopen after choosing guest
- **GIVEN** the neighbor previously continued as guest on this device
- **WHEN** they reopen the app
- **THEN** they enter the app directly without seeing the welcome screen

#### Scenario: Reopen after signing in
- **GIVEN** the neighbor signed in with an account on this device
- **WHEN** they reopen the app
- **THEN** they enter the app directly with their account, without seeing the welcome screen

## REMOVED Requirements

### Requirement: Login is not available yet
**Reason**: Sign-in is available (HU-19): «Ya tengo una cuenta» opens the sign-in screen.
**Migration**: See «"Ya tengo una cuenta" opens the sign-in screen» in this capability and the `account-login` capability.
