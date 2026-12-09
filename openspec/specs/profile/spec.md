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

### Requirement: Perfil lets the neighbor change their name or nickname
Perfil SHALL show the field «Nombre o apodo», for a guest and for an account, filled with the name saved for this neighbor, or empty when there is none. Saving SHALL store the name, trimmed, with 1 to 40 characters. The saved name SHALL be the one used for what the neighbor publishes or joins later. Reports and aportes already published SHALL keep their author name.

#### Scenario: Account changes its name
- **GIVEN** a neighbor with an account named «Diego André»
- **WHEN** they change «Nombre o apodo» to «Diego» and save it
- **THEN** the header of Perfil shows «Diego»
- **AND** the next report they publish with their name shows «Diego»

#### Scenario: Earlier reports keep their name
- **GIVEN** a neighbor with an account published a report as «Diego André»
- **WHEN** they change their name to «Diego»
- **THEN** that report still shows «Diego André»

#### Scenario: Guest saves a name
- **GIVEN** a neighbor with a guest session
- **WHEN** they write «Rosa, del Jr. 3» in «Nombre o apodo» and save it
- **THEN** the field keeps «Rosa, del Jr. 3» the next time they open Perfil on this device
- **AND** the header still shows «Vecino anónimo»

#### Scenario: Blank name
- **WHEN** the neighbor tries to save a name that is empty or only spaces
- **THEN** nothing is saved and a message in Spanish asks for the name

#### Scenario: Saving fails
- **WHEN** the name cannot be saved
- **THEN** the field keeps what they wrote and a message in Spanish asks them to try again

### Requirement: Perfil lists the neighbor's reports
Perfil SHALL show «Mis reportes · N», where N is how many reports the neighbor published, and a list of those reports from newest to oldest, each with its title and its status. Tapping one SHALL open its report page. With no reports, Perfil SHALL say so in Spanish. If the list cannot be loaded, Perfil SHALL say so and offer to try again.

#### Scenario: Two reports
- **GIVEN** a neighbor published «Basura en la esquina del parque» (Publicado) and later «Poste sin luz frente al colegio» (Derivado)
- **WHEN** they open Perfil
- **THEN** they see «Mis reportes · 2» with «Poste sin luz frente al colegio» first, marked «Derivado», then «Basura en la esquina del parque», marked «Publicado»

#### Scenario: Open a report
- **WHEN** the neighbor taps a report in «Mis reportes»
- **THEN** its report page opens

#### Scenario: No reports
- **GIVEN** a neighbor who has not published any report
- **WHEN** they open Perfil
- **THEN** «Mis reportes · 0» says in Spanish that they have not published reports yet

#### Scenario: Reports moved after signing in
- **GIVEN** a guest published a report and then signed in on this device
- **WHEN** they open Perfil with the account
- **THEN** «Mis reportes» includes that report

#### Scenario: Load fails
- **WHEN** «Mis reportes» cannot be loaded
- **THEN** Perfil says in Spanish that the reports could not be loaded and offers to try again

### Requirement: Perfil invites a guest to save the account
For a neighbor with a guest session, Perfil SHALL show the card «Guarda tu cuenta» with «Te enviamos un enlace mágico, sin contraseña. No pierdes lo publicado.», an email field and «Enviar enlace», which saves the account as `account-linking` defines. Perfil SHALL NOT show the card to a neighbor with an account.

#### Scenario: Guest
- **GIVEN** a neighbor with a guest session
- **WHEN** they open Perfil
- **THEN** they see the card «Guarda tu cuenta» with an email field and «Enviar enlace»

#### Scenario: Account
- **GIVEN** a neighbor with an account
- **WHEN** they open Perfil
- **THEN** the card «Guarda tu cuenta» is not shown

### Requirement: The API lists the caller's reports
The API SHALL let any caller with a valid session, anonymous or with an account, list the reports they published, newest first, with each report's id, title, status and publication date, and the total number of their reports. The list SHALL be paginated with a cursor. It SHALL NOT include reports of other neighbors nor reveal any user id. Without a valid token it SHALL answer 401.

#### Scenario: Own reports only
- **GIVEN** neighbor A published 2 reports and neighbor B published 1
- **WHEN** A lists their reports
- **THEN** the API answers 200 with A's 2 reports, newest first, and a total of 2

#### Scenario: No reports
- **WHEN** a caller who published nothing lists their reports
- **THEN** the API answers 200 with an empty list and a total of 0

#### Scenario: Next page
- **GIVEN** a caller published more reports than fit in one page
- **WHEN** they ask for the next page with the cursor of the first
- **THEN** the API returns the following reports, without repeating any

#### Scenario: No token
- **WHEN** the request carries no valid token
- **THEN** the API answers 401

### Requirement: Perfil shows «Ajustes» to an account
For a neighbor with an account, Perfil SHALL show «Ajustes» with the switches «Avisos por correo», «Notificaciones web» and «Reportes nuevos cerca», and «Mi zona». Each switch SHALL show the saved value and save a change at once; if saving fails, it SHALL go back to the previous value and say so in Spanish. A neighbor with a guest session SHALL NOT see «Ajustes».

#### Scenario: Defaults
- **GIVEN** a neighbor who just created an account
- **WHEN** they open Perfil
- **THEN** «Avisos por correo» and «Reportes nuevos cerca» are on, «Notificaciones web» is off and «Mi zona» is not set

#### Scenario: Turn off emails
- **WHEN** the neighbor turns «Avisos por correo» off
- **THEN** it stays off the next time they open Perfil and no more notice emails are sent

#### Scenario: Turn emails on again
- **GIVEN** a neighbor who unsubscribed from an email link
- **WHEN** they open Perfil
- **THEN** «Avisos por correo» is off, and turning it on sends emails again

#### Scenario: Guest
- **GIVEN** a neighbor with a guest session
- **WHEN** they open Perfil
- **THEN** «Ajustes» is not shown

#### Scenario: Saving fails
- **WHEN** a switch change cannot be saved
- **THEN** the switch returns to its previous value and a message in Spanish asks to try again

### Requirement: Perfil sets «Mi zona»
«Mi zona» SHALL show the saved point on a map, or say that it is not set. The neighbor SHALL be able to set it by moving the pin on a map of the neighborhood or with «Usar mi ubicación actual», and to remove it. The API SHALL store it only as a point and use it only to find nearby reports.

#### Scenario: Set with the map
- **WHEN** the neighbor places the pin on a street of the neighborhood and saves
- **THEN** «Mi zona» shows that point the next time they open Perfil

#### Scenario: Use current location
- **WHEN** the neighbor taps «Usar mi ubicación actual» and allows location
- **THEN** «Mi zona» is set to their current location

#### Scenario: Location denied
- **WHEN** they tap «Usar mi ubicación actual» and deny location
- **THEN** «Mi zona» does not change and a message in Spanish says they can place the pin on the map

#### Scenario: Remove
- **GIVEN** «Mi zona» is set
- **WHEN** the neighbor removes it
- **THEN** it is not set and no nearby notices are created for them

### Requirement: The API keeps the caller's notification settings
The API SHALL let a caller with an account read and change their «Avisos por correo», «Notificaciones web» and «Reportes nuevos cerca» settings, «Mi zona», and whether they were already asked about web notifications. A latitude or longitude out of range SHALL be answered with 400. It SHALL answer 403 to a guest and 401 without a valid token. It SHALL only read and change the caller's own settings.

#### Scenario: Read defaults
- **WHEN** a caller with an account who never changed anything reads their settings
- **THEN** emails and nearby reports are on, web notifications are off, there is no zone, and they were not asked

#### Scenario: Change one setting
- **WHEN** the caller turns emails off
- **THEN** only that setting changes

#### Scenario: Invalid zone
- **WHEN** the caller sets a zone with latitude 120
- **THEN** the API answers 400 and nothing changes

#### Scenario: Guest
- **WHEN** a caller with a guest session reads or changes settings
- **THEN** the API answers 403
