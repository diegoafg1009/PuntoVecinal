# email-notices Specification

## Purpose

Defines the notice emails (HU-24, PV-33): which news of followed reports are emailed, how several of them are grouped, what the email says, and how a neighbor stops them without signing in.

## Requirements

### Requirement: Aportes and status changes are emailed
When a notice is created for an aporte or a status change, a neighbor with an account, a registered email and «Avisos por correo» on SHALL get an email in Spanish with the report title, what happened and a link that opens the report. Comments, support and nearby reports SHALL NOT be emailed.

#### Scenario: Aporte
- **GIVEN** a neighbor with an account and email who follows a report, with «Avisos por correo» on
- **WHEN** another neighbor adds an aporte to it
- **THEN** they get an email with the report title, that it has a new aporte, and a link to the report

#### Scenario: Status change
- **WHEN** the status of a followed report changes to «En atención»
- **THEN** the follower gets an email saying the report is now «En atención»

#### Scenario: Comments and support
- **WHEN** a followed report gets comments or support
- **THEN** no email is sent for them

#### Scenario: Emails off
- **GIVEN** a follower with «Avisos por correo» off
- **WHEN** the report gets an aporte
- **THEN** no email is sent to them, and the notice is still in Avisos

### Requirement: News close together go in one email
Aporte and status news of the same report for the same neighbor SHALL be grouped: an email SHALL wait until no new item arrived for that report in the last 5 minutes, or until its oldest item waited 15 minutes, and then carry every item waiting. Items of different reports SHALL go in different emails.

#### Scenario: Three aportes in a row
- **GIVEN** a follower of a report
- **WHEN** three aportes are added to it within 3 minutes
- **THEN** they get one email that lists the three aportes

#### Scenario: Steady stream
- **GIVEN** aportes keep arriving to a report every 2 minutes
- **WHEN** the oldest unsent one has waited 15 minutes
- **THEN** an email is sent with all the ones waiting

### Requirement: Emails stop without signing in
Every notice email SHALL carry «Dejar de recibir estos correos». Opening it SHALL turn «Avisos por correo» off for that account without signing in, and show a page in Spanish confirming it and saying it can be turned on again in Perfil. The link SHALL only work for the account it was sent to, and SHALL NOT reveal the email nor the user id.

#### Scenario: Unsubscribe
- **GIVEN** a neighbor who got a notice email
- **WHEN** they open «Dejar de recibir estos correos» on a device where they are not signed in
- **THEN** a page says «Ya no te enviaremos avisos por correo» and that they can turn them on in Perfil
- **AND** they get no more notice emails

#### Scenario: Altered link
- **WHEN** someone opens the link with a token that the API did not issue
- **THEN** nothing changes and the page says the link does not work

#### Scenario: Mail apps' one-click unsubscribe
- **WHEN** the neighbor uses the unsubscribe button of their mail app
- **THEN** «Avisos por correo» is turned off as with the link

### Requirement: Emails need SMTP settings
The API SHALL send notice emails only when SMTP settings are configured. Without them it SHALL send nothing, keep notices and the rest of the app working, and log once that emails are disabled. A failed delivery SHALL be retried later and SHALL NOT block other emails.

#### Scenario: No SMTP
- **GIVEN** the API runs without SMTP settings
- **WHEN** a followed report gets an aporte
- **THEN** the notice appears in Avisos and no email is sent

#### Scenario: Server down
- **GIVEN** the SMTP server refuses a delivery
- **WHEN** the next delivery round runs
- **THEN** that email is tried again, and other neighbors' emails are sent
