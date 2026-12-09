# Spec Delta

## MODIFIED Requirements

### Requirement: The report page shows the report
The report page SHALL show the report's photos, category, status, title, author, publication date, place reference and details, then the «También me afecta» and «Aportar» buttons, the place on a map, and the thread of aportes and comments with the comment input, for any neighbor with or without an account. Parts the report does not have (details, reference) SHALL NOT be shown empty.

#### Scenario: Open a report
- **GIVEN** a report in Limpieza, «Publicado», published 2 hours ago by «Rosa», with the reference «Jr. Ejemplo cdra. 3», details, 2 photos, 14 affected, 3 aportes and 2 comments
- **WHEN** a neighbor opens its page
- **THEN** they see its photos, «Limpieza», «Publicado», the title, «Rosa · hace 2 h · Jr. Ejemplo cdra. 3» and the details
- **AND** below them «También me afecta · 14» and «Aportar»
- **AND** a map with a pin at the report's location and «Aportes y comentarios · 5»

#### Scenario: Aportes and comments in one thread
- **GIVEN** a report with an aporte with a photo and, after it, a comment
- **WHEN** a neighbor opens its page
- **THEN** the thread shows the aporte first, labeled «Aporte» and with its photo, and then the comment, without label nor photo

#### Scenario: Empty thread
- **GIVEN** a report without aportes nor comments
- **WHEN** a neighbor opens its page
- **THEN** «Aportes y comentarios · 0» says in Spanish that there is nothing yet, and the comment input is shown

#### Scenario: Without optional parts
- **GIVEN** a report without details and without a reference
- **WHEN** a neighbor opens its page
- **THEN** no empty details nor empty reference are shown

#### Scenario: Status labels
- **WHEN** the page shows the status
- **THEN** it uses the same Spanish labels as the cards of Inicio

## ADDED Requirements

### Requirement: The report page shows aportes and comments in one thread
Below the map, the report page SHALL show «Aportes y comentarios · N», where N counts aportes and comments, then one thread of both, oldest first, and the comment input. Each aporte SHALL carry the label «Aporte» and its photo when it has one; a comment SHALL carry neither.

#### Scenario: Count of both
- **GIVEN** a report with 3 aportes and 2 comments
- **WHEN** a neighbor opens its page
- **THEN** the thread is titled «Aportes y comentarios · 5»

#### Scenario: Oldest first
- **GIVEN** a comment written before an aporte on the same report
- **WHEN** a neighbor opens its page
- **THEN** the comment comes first in the thread and the aporte after it, labeled «Aporte»
