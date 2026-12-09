# Spec Delta

## ADDED Requirements

### Requirement: The report page invites a guest to save the account
When a guest arrives at a report page right after publishing or joining it, the page SHALL show at its top a notice that can be closed: «Guarda tu reporte» after publishing or «Guarda tu seguimiento» after joining, with «Si cambias de celular o borras el navegador, lo recuperas con tu correo. Es opcional.» and «Guardar con correo», which opens Perfil at the card «Guarda tu cuenta». It SHALL NOT be shown to a neighbor with an account, after a reload or when the page is opened later.

#### Scenario: After publishing as a guest
- **GIVEN** a neighbor with a guest session
- **WHEN** they publish a report
- **THEN** the report page shows «Guarda tu reporte» with «Guardar con correo», together with the notice «Reporte publicado»

#### Scenario: After joining as a guest
- **GIVEN** a neighbor with a guest session
- **WHEN** they join a report
- **THEN** the report page shows «Guarda tu seguimiento» with «Guardar con correo»

#### Scenario: Save with email
- **GIVEN** the notice is shown
- **WHEN** the neighbor taps «Guardar con correo»
- **THEN** Perfil opens showing the card «Guarda tu cuenta»

#### Scenario: Close
- **GIVEN** the notice is shown
- **WHEN** the neighbor closes it
- **THEN** the notice goes away and the report stays on screen

#### Scenario: With an account
- **GIVEN** a neighbor with an account
- **WHEN** they publish or join a report
- **THEN** the report page shows only «Reporte publicado» or «Te sumaste al reporte», without the invitation

#### Scenario: Reload
- **GIVEN** a guest saw the invitation
- **WHEN** they reload the report page or open it later
- **THEN** the invitation is not shown
