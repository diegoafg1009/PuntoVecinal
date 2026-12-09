# Spec Delta

## ADDED Requirements

### Requirement: Neighbors with an account publish with their account name
For a neighbor with an account, step 3 SHALL show «¿Cómo quieres publicarlo?» with their avatar, account name and «Se publica con los datos de tu cuenta.», and the switch «Reportar como anónimo», off by default. With it off, the report is sent with the account name as the author name. With it on, it is sent without an author name and step 3 says «Tu nombre no se mostrará en el reporte.».

#### Scenario: Default uses the account name
- **GIVEN** a neighbor signed in as «Diego André» on step 3
- **WHEN** they publish without touching the switch
- **THEN** the report is sent with the author name «Diego André»

#### Scenario: Report as anonymous
- **GIVEN** a neighbor with an account on step 3
- **WHEN** they turn «Reportar como anónimo» on and publish
- **THEN** the report is sent without an author name
- **AND** step 3 says «Tu nombre no se mostrará en el reporte.»

#### Scenario: No name field
- **GIVEN** a neighbor with an account on step 3
- **THEN** the switch «Mostrar mi nombre o apodo» and its name field are not shown
