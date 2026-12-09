# Spec Delta

## MODIFIED Requirements

### Requirement: Joining is anonymous unless the neighbor shows a name
For a neighbor without an account, the join screen SHALL offer the switch «Mostrar mi nombre o apodo», off by default. With it off, the aporte is shown as «Vecino anónimo». With it on, a name field of up to 40 characters appears, and the aporte is shown with that name. With the switch on and the name blank, the app SHALL NOT join and SHALL ask for the name in Spanish. When the neighbor saved a name in Perfil, turning the switch on SHALL fill the field with that name.

#### Scenario: Default is anonymous
- **WHEN** the neighbor joins without touching the switch
- **THEN** their aporte is shown as «Vecino anónimo»

#### Scenario: Show a name
- **WHEN** the neighbor turns the switch on, writes «Rosa» and joins
- **THEN** their aporte is shown as «Rosa»

#### Scenario: Saved name fills the field
- **GIVEN** a neighbor without an account saved «Rosa, del Jr. 3» in Perfil
- **WHEN** they turn the switch on in «Sumarte a este reporte»
- **THEN** the name field shows «Rosa, del Jr. 3»

#### Scenario: Switch on without a name
- **GIVEN** the switch is on and the name is empty or only spaces
- **WHEN** the neighbor taps «Sumarme a este reporte»
- **THEN** nothing is sent and a message in Spanish asks for the name or to turn the switch off
