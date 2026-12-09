# Proposal

## Why

Neighbors who publish or join a report have no way to learn how it moves without opening it again. EP-06 «Seguimiento y avisos» (Entrega 2) closes that gap with three stories:

- HU-23 (PV-32, «Seguir reportes y ver sus novedades»): a neighbor with an account follows the reports they publish or join, and sees their news in Avisos, plus «reportes nuevos cerca» of a reference location.
- HU-24 (PV-33, «Recibir avisos por correo»): the important news of followed reports also arrive by email, with a link to stop them without signing in.
- HU-25 (PV-34, «Activar notificaciones web»): the neighbor can opt in to browser notifications, asked once at the first follow and changeable in Perfil.

This change builds on `add-report-comments` (HU-17), which must be applied first: comments are one of the events notified here.

## What Changes

- **Following.** Publishing a report, marking «También me afecta» or adding an aporte follows that report automatically. The report page shows «Dejar de seguir» (and «Seguir» after unfollowing) to a neighbor with an account. The report detail says whether the caller follows it. Unmarking support does not unfollow.
- **What each news item produces.** One rule per kind of event, as agreed (modeled on how X and GitHub weigh events per channel):

  | News of a followed report | Avisos | Web notification | Email |
  |---|---|---|---|
  | Aporte | one per aporte | yes | yes |
  | Status change | one per change | yes | yes |
  | Comments | grouped per report («3 comentarios nuevos») | yes, grouped (replaces the previous one) | no |
  | «También me afecta» | grouped, only to the report's author | no | no |
  | New report within ~300 m of «Mi zona» | one per report | yes | no |

  Nobody is notified of their own action. Only neighbors with an account get notices; a guest's follows are kept and move to the account on sign-in.
- **Avisos (HU-23).** For an account, Avisos follows the Figma «12 · Avisos · con cuenta» (mobile and PC): notices newest first, grouped by date («Hoy», «Esta semana», «Antes»), each with an icon per kind, a title, a detail line (the report title, plus the category and distance for nearby reports), a relative date and an unread mark. Tapping one opens the report and marks it read.
- **Avisos for guests.** The HU-22 message still says that accounts will be available soon, which is no longer true. It now says that notices need an account and offers «Guardar mi cuenta» (the card in Perfil) and «Ya tengo cuenta» (sign-in).
- **Email (HU-24).** Aporte and status news are emailed with a link to the report. Several of them on the same report within a few minutes go in one email. Every email has «Dejar de recibir estos correos», which turns emails off without signing in. Perfil can turn them on again. The API sends through any SMTP server (`SMTP_*` settings, the local Supabase inbox in development); without SMTP settings, no email is sent and the rest works.
- **Web notifications (HU-25).** The first time a neighbor with an account follows a report, the app explains what notifications are for and asks if they want them. Saying no is remembered and the app does not ask again. Saying yes subscribes this browser; a notification opens the report. Perfil turns them on or off.
- **Perfil «Ajustes».** For an account: «Avisos por correo», «Notificaciones web», «Reportes nuevos cerca» and «Mi zona», a point on a map used for nearby reports. When there is no saved point and the neighbor already granted location to the app, opening Avisos saves the current location as «Mi zona».
- Out of scope: a badge with the unread count in the navigation, «marcar todo como leído» (the Figma draws a «Marcar leídos» button; it is left out on purpose and can be proposed later), notices for guests, the «Derivado, sin respuesta» label, the moderator/case manager panel that will change statuses (status notices are produced by any status change, whoever makes it), and web notifications on iOS outside an installed home-screen app.

## Capabilities

### New Capabilities
- `report-following`: following reports automatically, «Seguir» / «Dejar de seguir», and the API that tells and changes whether the caller follows a report.
- `email-notices`: emailing aporte and status news of followed reports, grouping them, and unsubscribing without signing in.
- `web-notifications`: asking once for browser notifications, subscribing a browser, delivering notifications that open the report, and turning them off.

### Modified Capabilities
- `notices`: Avisos lists notices for an account, which events create them, how comments and support are grouped, read state, and nearby reports. The message for guests drops «próximamente» and offers saving the account or signing in.
- `profile`: Perfil gains «Ajustes» for an account: email, web notifications, nearby reports and «Mi zona».
- `account-login`: a guest's follows move to the account on sign-in.

## Impact

- Contract: a new `notices` module (`openapi/modules/notices.yaml`, `openapi/config/notices.yaml`) with follow/unfollow, the notice list and mark-read, the caller's notification settings and «Mi zona», push subscriptions, and a public email unsubscribe operation. `Report` in `reports.yaml` gains `following`.
- Database: a migration with `report_follows`, `report_events`, `notices`, `notification_settings`, `push_subscriptions` and `email_queue`, plus triggers that follow reports, record events when reports, aportes, comments, support and statuses change, and keep each account's settings row and email in step with Supabase Auth.
- Backend: new module `internal/notices` (handlers, service, repository, background worker), `internal/platform/mailer` (SMTP) and `internal/platform/webpush` (VAPID). New settings `SMTP_*`, `WEBPUSH_*`, `APP_PUBLICURL`, `API_PUBLICURL`, `EMAIL_UNSUBSCRIBESECRET`. New dependency: `github.com/SherClockHolmes/webpush-go`. The guest transfer in `internal/auth` also moves follows.
- Frontend: `pages/notices.vue`, `pages/profile.vue` («Ajustes»), the report page («Seguir» / «Dejar de seguir»), the first-follow dialog, a service worker in `public/` for notifications, and a public `/unsubscribe` page. The push public key comes from the API, so the frontend needs no new setting.
