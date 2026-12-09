# Spec Delta

## ADDED Requirements

### Requirement: Neighbors with an account join with their account name
For a neighbor with an account, the join screen SHALL show their avatar, account name and «Te sumas con los datos de tu cuenta.», and the switch «Sumarme como anónimo», off by default, instead of «Mostrar mi nombre o apodo». With it off, the aporte is sent with the account name. With it on, it is sent without an author name and the screen says «Tu nombre no se mostrará en este reporte.».

#### Scenario: Default uses the account name
- **GIVEN** a neighbor signed in as «Diego André» on the join screen
- **WHEN** they join without touching the switch
- **THEN** their aporte is shown as «Diego André»

#### Scenario: Join as anonymous
- **GIVEN** a neighbor with an account on the join screen
- **WHEN** they turn «Sumarme como anónimo» on and join
- **THEN** their aporte is shown as «Vecino anónimo»
- **AND** the screen says «Tu nombre no se mostrará en este reporte.»
