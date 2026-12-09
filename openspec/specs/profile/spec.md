# profile Specification

## Purpose

Defines the Perfil screen, where a neighbor sees who they are in the app and reaches the account actions. This capability starts with the identity header and sign-in/sign-out (HU-19); later stories add the name, «Mis reportes» and settings.

## Requirements

### Requirement: Perfil shows who the neighbor is
Perfil SHALL show an avatar and the neighbor's identity. With an account, it shows the account name and «<correo> · cuenta guardada». Without an account, it shows «Vecino anónimo» and «Sesión solo en este celular».

#### Scenario: With an account
- **GIVEN** a neighbor signed in as «Diego André» with «diego@correo.com»
- **WHEN** they open Perfil
- **THEN** they see «Diego André» and «diego@correo.com · cuenta guardada»

#### Scenario: Without an account
- **GIVEN** a neighbor with an anonymous session
- **WHEN** they open Perfil
- **THEN** they see «Vecino anónimo» and «Sesión solo en este celular»

### Requirement: Perfil offers signing in or out
Perfil SHALL offer «Cerrar sesión» to a neighbor with an account and «Iniciar sesión» to a neighbor without one. «Iniciar sesión» SHALL open the sign-in screen, and «Cerrar sesión» SHALL sign the neighbor out as `account-login` defines.

#### Scenario: Sign out from Perfil
- **GIVEN** a neighbor with an account on Perfil
- **WHEN** they tap «Cerrar sesión»
- **THEN** they are signed out and the welcome screen is shown

#### Scenario: Sign in from Perfil
- **GIVEN** a neighbor with an anonymous session on Perfil
- **WHEN** they tap «Iniciar sesión»
- **THEN** the sign-in screen opens
