# report-comments Specification

## Purpose

Defines public comments on a report (HU-17, PV-26): the API that adds them and lists them together with the aportes, and the comment input and thread on the report page, so neighbors can talk about a problem without private messages.

## Requirements

### Requirement: A neighbor comments on a report
The API SHALL let a caller with a valid session, anonymous or with an account, add a comment to an existing report. A comment is a text of 1 to 500 characters (trimmed) and optionally an author name of up to 40 characters (trimmed). The API SHALL answer with the created comment: its id, text, author name (empty when it has none) and date.

#### Scenario: Comment
- **WHEN** a caller adds «¿Alguien sabe si ya vino la municipalidad?» to a report
- **THEN** the API answers 201 with the comment's id, that text, its author name and its date

#### Scenario: Invalid data
- **WHEN** the text is empty or only spaces, the text exceeds 500 characters, or the author name exceeds 40 characters
- **THEN** the API answers 400 and creates nothing

#### Scenario: Unknown report
- **WHEN** the report does not exist, or the id is not valid
- **THEN** the API answers 404 and creates nothing

#### Scenario: No token
- **WHEN** the request carries no valid token
- **THEN** the API answers 401 and creates nothing

### Requirement: A comment does not mark support
Adding a comment SHALL NOT mark «También me afecta» for the caller and SHALL NOT change the report's affected count nor its status.

#### Scenario: Comment from a neighbor who does not support the report
- **GIVEN** a report that affects 14
- **WHEN** a neighbor who does not support it adds a comment
- **THEN** the report still affects 14 and that neighbor's support state is still «none»

### Requirement: Comments are anonymous unless named
A comment without an author name, or with only spaces, SHALL be public as «Vecino anónimo». The API SHALL record the user id of the session that wrote each comment and SHALL NOT reveal it in any response.

#### Scenario: Anonymous comment
- **WHEN** a comment is added without an author name
- **THEN** it has no public author name and no response carries the session's user id

#### Scenario: Named comment
- **WHEN** a comment is added with the author name «Rosa»
- **THEN** it is shown with the author «Rosa»

### Requirement: Comment rate is limited
The API SHALL allow one neighbor to add at most 20 comments, across all reports, in any 10-minute window. Over that limit it SHALL answer 429 with how many seconds to wait, and create nothing.

#### Scenario: Limit exceeded
- **GIVEN** a neighbor who added 20 comments in the last 10 minutes
- **WHEN** they add another one
- **THEN** the API answers 429 with how many seconds to wait and nothing is created

#### Scenario: Limit is per neighbor
- **GIVEN** one neighbor reached the limit
- **WHEN** a different neighbor adds a comment
- **THEN** it is created

### Requirement: The API lists a report's aportes and comments together
The API SHALL return a report's aportes and comments in one list, oldest first, in pages of at most the requested size (20 by default, between 1 and 50), with an opaque cursor for the next page, or none when there are no more. Each item SHALL say whether it is an aporte or a comment and carry its id, text, author name (empty when it has none) and date; an aporte also carries its photo link (empty when it has no photo). No item SHALL carry a user id.

#### Scenario: Mixed and oldest first
- **GIVEN** an aporte at 10:00, a comment at 11:00 and an aporte at 12:00
- **WHEN** a caller lists the report's thread
- **THEN** the items come in the order 10:00 aporte, 11:00 comment, 12:00 aporte

#### Scenario: Two pages
- **GIVEN** a report with 15 aportes and 10 comments
- **WHEN** a caller asks for the first page without a size and then for the page of its cursor
- **THEN** the first page has 20 items and a cursor, and the second has the other 5 and no cursor, with none repeated

#### Scenario: Empty thread
- **WHEN** a report has no aportes and no comments
- **THEN** the API answers 200 with an empty list and no cursor

#### Scenario: Unknown report or invalid paging
- **WHEN** the report does not exist, the cursor is not one the API issued, or the size is out of range
- **THEN** the API answers 404 for the report, or 400 for the cursor or size

#### Scenario: No token
- **WHEN** the request carries no valid token
- **THEN** the API answers 401

### Requirement: The report page offers a comment input
Below the thread, the report page SHALL show the field «Escribe un comentario» and a send button, for any neighbor with or without an account. Sending SHALL add the comment and show it at the end of the thread with its author and date, empty the field and update the count of «Aportes y comentarios».

#### Scenario: Send a comment
- **GIVEN** a report whose page shows «Aportes y comentarios · 5»
- **WHEN** the neighbor writes «Yo también lo vi ayer» and sends it
- **THEN** the comment appears at the end of the thread with its author and «hace un momento»
- **AND** the field is empty and the title says «Aportes y comentarios · 6»

#### Scenario: Empty text
- **WHEN** the field is empty or only spaces
- **THEN** the send button does nothing and nothing is sent

#### Scenario: Too long
- **WHEN** the neighbor writes more than 500 characters
- **THEN** the field does not accept more and says how many characters remain

#### Scenario: Sending fails
- **WHEN** the comment cannot be sent
- **THEN** the field keeps the text and a message in Spanish asks to try again

#### Scenario: Too many comments
- **WHEN** the API answers that the neighbor reached the comment limit
- **THEN** the field keeps the text and a message in Spanish says to wait a few minutes

### Requirement: The comment uses the neighbor's chosen name
For a guest, the comment input SHALL offer the switch «Mostrar mi nombre o apodo», off at start; when it is on, a name field filled with the neighbor's saved name is shown, and the comment carries that name. For an account, the comment SHALL carry the account name unless the neighbor turns on «Comentar como anónimo». A comment sent without a name SHALL show «Vecino anónimo».

#### Scenario: Guest without a name
- **GIVEN** a neighbor with a guest session and the switch off
- **WHEN** they send a comment
- **THEN** it appears as «Vecino anónimo»

#### Scenario: Guest with a nickname
- **GIVEN** a guest who turns on «Mostrar mi nombre o apodo» and writes «Rosa, del Jr. 3»
- **WHEN** they send a comment
- **THEN** it appears as «Rosa, del Jr. 3»

#### Scenario: Switch on without a name
- **GIVEN** a guest with the switch on and the name blank
- **WHEN** they try to send a comment
- **THEN** nothing is sent and a message in Spanish asks for the name or to turn the switch off

#### Scenario: Account
- **GIVEN** a neighbor signed in as «Diego André»
- **WHEN** they send a comment with «Comentar como anónimo» off
- **THEN** it appears as «Diego André»

#### Scenario: Account as anonymous
- **GIVEN** a neighbor signed in as «Diego André»
- **WHEN** they turn on «Comentar como anónimo» and send a comment
- **THEN** it appears as «Vecino anónimo»

### Requirement: There are no private messages
The app SHALL NOT offer any way to write privately to another neighbor. Authors in the thread SHALL NOT be links to a profile or a conversation.

#### Scenario: Look for a private message
- **GIVEN** a neighbor on a report page with comments from other neighbors
- **WHEN** they look for a way to write to one of them in private
- **THEN** there is none, and tapping an author's name opens nothing
