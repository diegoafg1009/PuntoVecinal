# Spec Delta

## MODIFIED Requirements

### Requirement: «Aportar» opens «Sumarte a este reporte»
The report page SHALL offer an «Aportar» button. It opens the same «Sumarte a este reporte» screen used from Reportar, with that report's card, the name choice, «Sumarme a este reporte» and «No es el mismo, volver». Here «Tu aporte» starts empty: the neighbor writes the text and can take or choose one photo. The card shows the distance only when the neighbor's location is already known. The photo SHALL be cleaned and reduced on the device before it is sent.

#### Scenario: Open the screen
- **GIVEN** a report that affects 14
- **WHEN** the neighbor taps «Aportar» on its page
- **THEN** «Sumarte a este reporte» shows the report's card with «a 14 les afecta», «Tu apoyo se suma a este caso; no se crea uno nuevo.», the switch «Mostrar mi nombre o apodo» off, and «Tu aporte» with an empty text field and a way to add one photo

#### Scenario: Open the screen with an account
- **GIVEN** a neighbor signed in as «Diego André»
- **WHEN** they tap «Aportar» on a report's page
- **THEN** «Sumarte a este reporte» shows «Diego André», «Te sumas con los datos de tu cuenta.» and the switch «Sumarme como anónimo» off, instead of «Mostrar mi nombre o apodo»

#### Scenario: Distance unknown
- **GIVEN** the neighbor never shared their location
- **WHEN** they open the screen from «Aportar»
- **THEN** the card shows no distance

#### Scenario: Go back
- **GIVEN** the neighbor wrote part of an aporte
- **WHEN** they tap «No es el mismo, volver» or the back button
- **THEN** the report page is shown again and nothing is sent

#### Scenario: Empty text
- **WHEN** the neighbor taps «Sumarme a este reporte» with the text empty or only spaces
- **THEN** nothing is sent and a message in Spanish says the text is missing

#### Scenario: Switch on without a name
- **GIVEN** the switch is on and the name is blank
- **WHEN** the neighbor taps «Sumarme a este reporte»
- **THEN** nothing is sent and a message in Spanish asks for the name or to turn the switch off

#### Scenario: Replace the photo
- **GIVEN** the neighbor added a photo
- **WHEN** they remove it and add another one
- **THEN** only the new photo is kept

#### Scenario: Photo with device location
- **GIVEN** the neighbor chooses a photo whose file carries the device location
- **WHEN** it is added to «Tu aporte»
- **THEN** the photo kept for sending carries no location nor other hidden file data
