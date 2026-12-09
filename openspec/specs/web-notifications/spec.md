# web-notifications Specification

## Purpose

Defines browser notifications (HU-25, PV-34): asking a neighbor with an account once whether they want them, subscribing a browser, delivering a notification that opens the report, and turning them off.

## Requirements

### Requirement: The app asks once, at the first follow
The first time a neighbor with an account follows a report, if the browser supports notifications and they were never asked, the app SHALL explain what notifications are for and ask whether they want them, with «Activar» and «Ahora no». Only «Activar» SHALL trigger the browser's permission request. After «Ahora no», or after «Activar» once the browser allowed or blocked notifications, the app SHALL NOT ask again by itself; the neighbor can turn them on in Perfil.

#### Scenario: First follow
- **GIVEN** a neighbor with an account who was never asked
- **WHEN** they publish, join or mark «También me afecta» for the first time
- **THEN** a dialog explains that notifications tell them at once when a followed report changes, and offers «Activar» and «Ahora no»

#### Scenario: Not now
- **GIVEN** the neighbor tapped «Ahora no»
- **WHEN** they follow more reports, on this or another device
- **THEN** the dialog is not shown again and they get no web notifications

#### Scenario: Guest
- **GIVEN** a neighbor with a guest session
- **WHEN** they follow a report
- **THEN** the dialog is not shown

#### Scenario: Browser without notifications
- **GIVEN** a browser that does not support notifications
- **WHEN** the neighbor follows their first report
- **THEN** the dialog is not shown

### Requirement: A failed activation asks again
If «Activar» fails after the browser allowed notifications, for example because the browser's push service refuses the subscription, the app SHALL say in Spanish that notifications could not be turned on, leave them off, and ask again at the next follow.

#### Scenario: Activating fails
- **GIVEN** the neighbor tapped «Activar» and allowed notifications, but the browser could not subscribe
- **WHEN** the subscription fails
- **THEN** a message in Spanish says notifications could not be turned on and «Notificaciones web» stays off

#### Scenario: Next follow after a failure
- **GIVEN** activating notifications failed for the neighbor
- **WHEN** they follow another report
- **THEN** the dialog is shown again

### Requirement: Accepting subscribes this browser
Tapping «Activar» and granting the browser permission SHALL turn «Notificaciones web» on and subscribe this browser. If the browser permission is denied, the app SHALL say in Spanish that notifications are blocked in the browser and leave them off.

#### Scenario: Accept
- **WHEN** the neighbor taps «Activar» and allows notifications in the browser
- **THEN** «Notificaciones web» is on and this browser receives them

#### Scenario: Browser denies
- **WHEN** the neighbor taps «Activar» and blocks notifications in the browser
- **THEN** a message says notifications are blocked in the browser settings and they stay off

### Requirement: A web notification announces news and opens the report
For a neighbor with «Notificaciones web» on, each new aporte, status change, comment notice or nearby-report notice SHALL send a notification to each of their subscribed browsers, with the report title and what happened. A comment notification SHALL replace the previous comment notification of the same report. Support SHALL NOT be notified this way. Tapping a notification SHALL open the report and mark its notice read.

#### Scenario: Aporte
- **GIVEN** a neighbor with notifications on who follows a report
- **WHEN** another neighbor adds an aporte to it
- **THEN** their browser shows a notification with the report title and «Nuevo aporte»

#### Scenario: Open
- **WHEN** they tap the notification
- **THEN** the app opens on that report and the notice is read in Avisos

#### Scenario: Several comments
- **WHEN** three comments arrive on a followed report
- **THEN** the browser shows one notification for that report, saying «3 comentarios nuevos»

#### Scenario: Off
- **GIVEN** a neighbor who never accepted notifications
- **WHEN** a followed report has news
- **THEN** no web notification is sent

#### Scenario: Browser gone
- **WHEN** a subscribed browser no longer accepts notifications
- **THEN** its subscription is removed and the other browsers keep receiving them

### Requirement: Notifications are turned off from Perfil
Turning «Notificaciones web» off in Perfil SHALL stop every web notification for that account and remove this browser's subscription. Turning it on SHALL ask the browser permission if needed and subscribe this browser.

#### Scenario: Turn off
- **GIVEN** a neighbor with notifications on
- **WHEN** they turn «Notificaciones web» off in Perfil
- **THEN** followed reports' news no longer send them web notifications

#### Scenario: Turn on after saying no
- **GIVEN** a neighbor who tapped «Ahora no»
- **WHEN** they turn «Notificaciones web» on in Perfil and allow it in the browser
- **THEN** they receive web notifications

### Requirement: Notifications need server keys
The API SHALL send web notifications only when its push keys are configured. Without them it SHALL send none, Perfil SHALL NOT offer «Notificaciones web», the first-follow dialog SHALL NOT be shown, and the rest of the app SHALL work.

#### Scenario: No keys
- **GIVEN** the app runs without push keys
- **WHEN** a neighbor with an account follows their first report
- **THEN** no dialog is shown and Perfil has no «Notificaciones web» switch
