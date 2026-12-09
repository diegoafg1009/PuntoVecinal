# notices Specification

## Purpose
Defines the Avisos section, where neighbors will follow news about the reports they care about. For now it only covers what a neighbor without an account sees there (HU-22, PV-31).

## Requirements

### Requirement: Avisos explains that it needs an account
For a neighbor without an account, Avisos SHALL show, in place of a list, a message saying that notices require an account and that saving theirs with an email keeps what they published. It SHALL offer «Guardar mi cuenta», which opens the «Guarda tu cuenta» card in Perfil, and «Ya tengo cuenta», which opens the sign-in screen. It SHALL NOT say that accounts are coming soon. A neighbor with an account SHALL see their notices instead of this message.

#### Scenario: Open Avisos without an account
- **GIVEN** the neighbor entered without an account
- **WHEN** they open Avisos
- **THEN** a message says that notices require an account and that saving it with an email keeps what they published
- **AND** it offers «Guardar mi cuenta» and «Ya tengo cuenta»
- **AND** no list of notices is shown
- **AND** nothing says that accounts will be available soon

#### Scenario: Save the account from Avisos
- **GIVEN** the neighbor without an account is on Avisos
- **WHEN** they tap «Guardar mi cuenta»
- **THEN** Perfil opens at the «Guarda tu cuenta» card

#### Scenario: Sign in from Avisos
- **GIVEN** the neighbor without an account is on Avisos
- **WHEN** they tap «Ya tengo cuenta»
- **THEN** the sign-in screen opens

#### Scenario: Open Avisos with an account
- **GIVEN** a neighbor signed in with an account
- **WHEN** they open Avisos
- **THEN** they see their notices and not the message

#### Scenario: No way to a screen that does not exist
- **GIVEN** the neighbor without an account is on Avisos
- **WHEN** they read the message
- **THEN** its only buttons are «Guardar mi cuenta» and «Ya tengo cuenta», and both open screens that exist

#### Scenario: Navigation keeps working
- **GIVEN** the neighbor is on Avisos
- **WHEN** they move to another section from the navigation
- **THEN** that section opens as it does from any other section

### Requirement: News of a followed report creates notices
Each news item of a report SHALL create a notice for every neighbor with an account who follows it, except the neighbor who caused it: one notice per aporte and one per status change. A guest SHALL get no notice. Notices SHALL NOT reveal who caused them beyond the public author name of an aporte.

#### Scenario: Aporte
- **GIVEN** a neighbor with an account who follows «Poste sin luz frente al colegio»
- **WHEN** another neighbor adds an aporte to it
- **THEN** the follower gets a notice that the report has a new aporte, with its date, unread

#### Scenario: Status change
- **GIVEN** a neighbor with an account who follows a report
- **WHEN** its status changes from «Publicado» to «Derivado»
- **THEN** they get a notice saying the report is now «Derivado»

#### Scenario: Own action
- **WHEN** a follower adds an aporte to a report they follow
- **THEN** they get no notice for it

#### Scenario: Not following
- **GIVEN** a neighbor who unfollowed a report
- **WHEN** it gets an aporte
- **THEN** they get no notice

#### Scenario: Guest
- **GIVEN** a neighbor with a guest session who follows a report
- **WHEN** it gets an aporte
- **THEN** no notice is created for them

### Requirement: Comments are grouped in one notice per report
New comments on a followed report SHALL create one notice per report and follower, not one per comment. While that notice is unread, each new comment SHALL update it with the number of new comments and move it to the top. Once it is read, the next comment SHALL start a new one.

#### Scenario: Three comments
- **GIVEN** a follower with no unread comment notice for a report
- **WHEN** three other neighbors comment on it
- **THEN** the follower has one unread notice «3 comentarios nuevos» for that report

#### Scenario: After reading
- **GIVEN** a follower read the comment notice of a report
- **WHEN** another neighbor comments on it
- **THEN** a new notice «1 comentario nuevo» is created

### Requirement: Support is notified only to the author, grouped
Marks of «También me afecta» SHALL create a notice only for the report's author, when they have an account and follow it, grouped like comments: one unread notice per report that shows the current affected count. Other followers SHALL get no notice for support.

#### Scenario: Author
- **GIVEN** an author with an account whose report affects 12
- **WHEN** three neighbors mark «También me afecta»
- **THEN** the author has one unread notice saying the report now affects 15

#### Scenario: Other followers
- **GIVEN** a neighbor who follows a report they did not publish
- **WHEN** someone marks «También me afecta» on it
- **THEN** they get no notice

### Requirement: New reports near «Mi zona» create notices
When a report is published within 300 m of a neighbor's «Mi zona», a neighbor with an account and «Reportes nuevos cerca» on SHALL get one notice for it, unless they published it.

#### Scenario: Nearby report
- **GIVEN** a neighbor with an account whose «Mi zona» is set and «Reportes nuevos cerca» is on
- **WHEN** another neighbor publishes a report 200 m away
- **THEN** they get a notice «Reporte nuevo cerca» with that report

#### Scenario: Category and distance
- **GIVEN** a neighbor whose «Mi zona» is set
- **WHEN** an «Alumbrado» report is published 200 m away
- **THEN** the nearby notice carries the report's category and a distance of about 200 m, fixed when the notice is created

#### Scenario: Too far
- **WHEN** a report is published 500 m away from «Mi zona»
- **THEN** no nearby notice is created

#### Scenario: Turned off or no zone
- **GIVEN** a neighbor with «Reportes nuevos cerca» off, or without «Mi zona»
- **WHEN** a report is published nearby
- **THEN** no nearby notice is created for them

### Requirement: Avisos lists the notices of an account
For a neighbor with an account, Avisos SHALL show their notices newest first, grouped by date under «Hoy», «Esta semana» and «Antes», each with an icon for its kind, a title saying what happened, a detail line, its relative date and an unread mark when unread. With no notices, Avisos SHALL say so in Spanish. If they cannot be loaded, Avisos SHALL say so and offer to try again. More SHALL load as the neighbor reaches the end. Avisos SHALL NOT offer a button to mark every notice read.

#### Scenario: List
- **GIVEN** a neighbor with an account and two notices, one read and a newer one unread
- **WHEN** they open Avisos
- **THEN** they see the unread one first, marked as unread, and then the read one

#### Scenario: Groups by date
- **GIVEN** a neighbor with a notice from today and another from three days ago
- **WHEN** they open Avisos
- **THEN** the first appears under «Hoy» and the second under «Esta semana»

#### Scenario: Empty
- **GIVEN** a neighbor with an account and no notices
- **WHEN** they open Avisos
- **THEN** a message in Spanish says they have no notices yet and that they will see news of the reports they follow

#### Scenario: Load fails
- **WHEN** the notices cannot be loaded
- **THEN** Avisos says so in Spanish and offers «Reintentar»

### Requirement: Each notice in Avisos describes what happened
The detail line of a notice SHALL be the report title and the new status for a status change, and the report title for an aporte, for comments and for support, except a nearby report, which shows the report category and distance. The title of a status change SHALL be «Tu reporte cambió de estado» for the report's author and «El reporte cambió de estado» for any other follower.

#### Scenario: Detail lines
- **GIVEN** a nearby notice for an «Alumbrado» report 200 m away and a notice of three new comments
- **WHEN** they open Avisos
- **THEN** the nearby one reads «Nuevo reporte cerca de ti» with «Alumbrado · 200 m», and the comment one reads «3 comentarios nuevos» with only the report title

#### Scenario: Status title for a follower
- **GIVEN** a status notice of a report the neighbor follows but did not publish
- **WHEN** they open Avisos
- **THEN** its title is «El reporte cambió de estado»

### Requirement: Opening a notice opens the report and marks it read
Tapping a notice SHALL open its report and mark the notice read. The API SHALL let a caller mark only their own notices read, and SHALL answer 404 for a notice that is not theirs.

#### Scenario: Tap a notice
- **GIVEN** an unread notice about «Poste sin luz frente al colegio»
- **WHEN** the neighbor taps it
- **THEN** the report page opens and, back in Avisos, the notice is no longer marked unread

#### Scenario: Someone else's notice
- **WHEN** a caller marks a notice of another neighbor read
- **THEN** the API answers 404 and nothing changes

### Requirement: The API lists the caller's notices
The API SHALL return the caller's notices, newest first by their last update, paginated with a cursor, together with the number of unread notices. It SHALL answer 403 to a guest and 401 without a valid token.

#### Scenario: Own notices only
- **GIVEN** neighbors A and B with accounts and notices each
- **WHEN** A lists their notices
- **THEN** only A's notices are returned, with the unread count

#### Scenario: Guest
- **WHEN** a caller with a guest session lists notices
- **THEN** the API answers 403

#### Scenario: No token
- **WHEN** the request carries no valid token
- **THEN** the API answers 401

### Requirement: Each notice carries what Avisos needs to describe it
Each listed notice SHALL carry its id, kind, date and read state, and its report's id, title and category, and whether the report is the caller's own. It SHALL also carry what its kind needs: the number it groups (comments) or the affected count (support), the new status (status change), the author name (aporte), and the distance in meters from «Mi zona» (nearby). Fields a kind does not use SHALL be null.

#### Scenario: Comment notice
- **GIVEN** a follower with an unread comment notice
- **WHEN** they list their notices
- **THEN** that notice carries the count of comments and no author name, status or distance

#### Scenario: Own report
- **GIVEN** the caller published a report and follows another one
- **WHEN** they list their notices
- **THEN** the notices of the first report say it is their own and those of the second do not

### Requirement: Opening Avisos sets «Mi zona» from a granted location
When a neighbor with an account opens Avisos, has no «Mi zona» saved, and has already granted location to the app, the app SHALL save the current location as «Mi zona» without asking. The app SHALL NOT ask for location permission from Avisos.

#### Scenario: Permission already granted
- **GIVEN** a neighbor with an account without «Mi zona» who already granted location to the app
- **WHEN** they open Avisos
- **THEN** their current location is saved as «Mi zona»

#### Scenario: Permission not granted
- **GIVEN** a neighbor who never granted location
- **WHEN** they open Avisos
- **THEN** no permission is asked and «Mi zona» stays empty

#### Scenario: Zone already set
- **GIVEN** a neighbor who set «Mi zona» in Perfil
- **WHEN** they open Avisos somewhere else
- **THEN** «Mi zona» does not change
