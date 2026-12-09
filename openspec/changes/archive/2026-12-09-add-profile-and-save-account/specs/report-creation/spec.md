# Spec Delta

## MODIFIED Requirements

### Requirement: Neighbors without an account choose how they appear
For a neighbor without an account, step 3 SHALL offer the switch «Mostrar mi nombre o apodo», off by default. With it off, the report is published as «Vecino anónimo». With it on, a name field (up to 40 characters) appears and the report is published with that name. When the neighbor saved a name in Perfil, turning the switch on SHALL fill the field with that name, which they can still change for this report.

#### Scenario: Default is anonymous
- **GIVEN** a neighbor without an account on step 3
- **WHEN** they publish without touching the switch
- **THEN** the report is sent without an author name
- **AND** step 3 says the report will appear as «Vecino anónimo»

#### Scenario: Show a name
- **GIVEN** a neighbor without an account
- **WHEN** they turn the switch on, write «Rosa» and publish
- **THEN** the report is sent with the author name «Rosa»

#### Scenario: Saved name fills the field
- **GIVEN** a neighbor without an account saved «Rosa, del Jr. 3» in Perfil
- **WHEN** they reach step 3
- **THEN** the switch is off
- **AND** turning it on shows «Rosa, del Jr. 3» in the name field

#### Scenario: Switch on without a name
- **GIVEN** the switch is on and the name field is empty or only spaces
- **WHEN** the neighbor taps «Publicar»
- **THEN** nothing is sent
- **AND** a message in Spanish asks for the name or to turn the switch off

#### Scenario: Switch turned off again
- **GIVEN** the neighbor turned the switch on and wrote a name
- **WHEN** they turn it off and publish
- **THEN** the report is sent without an author name
