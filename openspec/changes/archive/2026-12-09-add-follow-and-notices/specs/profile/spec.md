# Spec Delta

## ADDED Requirements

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
