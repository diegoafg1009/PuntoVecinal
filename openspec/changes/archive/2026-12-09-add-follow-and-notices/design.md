# Design

## Context

See proposal.md for why. The current state that shapes the approach:

- **Depends on `add-report-comments`**: `report_comments` must exist (migration applied) before this change's migration, and the `account-login` deltas here already include comments.
- **Where news happens today:** publishing (`reports` insert), «También me afecta» (`report_supports` insert), aportes (`report_contributions` insert, also from joining), comments (`report_comments` insert). Status changes have no operation yet; the case manager panel will add one. Each lives in the `reports` module's repository, and modules do not share transactions.
- **Guest transfer** (`internal/auth/repository`) moves rows with `UPDATE`, never `INSERT`, in one transaction.
- **Accounts:** the API only knows the caller's id and anonymous flag from the JWT. Emails and the anonymous flag live in `auth.users`, which sqlc cannot see (its schema is `supabase/migrations/` only, and no query touches `auth.users` today).
- **Background work:** `main.go` already runs `reports.RunEmbeddingBackfill` as a goroutine stopped with the server context.
- **Location:** `useNeighborLocation` keeps the position in memory and a `pv:location-shared` flag in `localStorage`; nothing is stored on the server.
- **Frontend:** `pages/notices.vue` shows the HU-22 message to guests and `ComingSoon` to accounts. The global middleware sends any path except `/welcome`, `/login` and `/auth/callback` to `/welcome` without a session. There is no service worker. Perfil already has the name field, «Mis reportes» and the save-account card. Figma `13 · Perfil · con cuenta` (`5592:4294`) has the «Ajustes» block.

## Goals / Non-Goals

**Goals:**
- Capture every news item atomically with the change that causes it, without coupling `reports` to `notices`.
- Deliver notices, emails and pushes asynchronously, so a slow SMTP or push service never slows down publishing.
- Run correctly with more than one API instance.

**Non-Goals:**
- A notification preferences matrix per kind (only the three switches).
- Real-time updates of Avisos while it is open (it refetches on focus).
- Making the app a PWA (manifest, install prompt).

## Decisions

### 1. News is captured by database triggers into `report_events`

Triggers (`security definer`, `set search_path = ''`) on:

| Table / change | Follows | Event |
|---|---|---|
| `reports` insert | author follows | `published` (actor = author) |
| `reports` update of `status` (old ≠ new) | — | `status` (actor null, payload = new status) |
| `report_supports` insert | supporter follows | `support` (actor = supporter) |
| `report_contributions` insert | author follows | `aporte` (actor = author, payload = contribution id) |
| `report_comments` insert | — | `comment` (actor = author) |

`report_follows (report_id, user_id, created_at, primary key (report_id, user_id))`, follows inserted with `on conflict do nothing`.
`report_events (id bigserial, report_id, kind, actor_id, payload jsonb, created_at, processed_at)` with a partial index on unprocessed rows.

**Why triggers:** the follow and the event are committed in the same transaction as the aporte or support, whichever module writes it, and a future status operation from the case manager panel produces status notices with no extra code. The guest transfer uses `UPDATE`, so it fires none of them.
**Alternative rejected:** calling a notices service from the `reports` service. It couples the modules, cannot share the transaction (a crash between the two loses the event), and every future writer must remember to call it.

### 2. Accounts and their emails: `notification_settings`, kept by a trigger on `auth.users`

```
notification_settings (
  user_id uuid primary key references auth.users on delete cascade,
  email text,                        -- copy of auth.users.email, null until confirmed
  email_enabled bool default true,
  web_push_enabled bool default false,
  web_push_asked bool default false,
  nearby_enabled bool default true,
  zone geography(Point,4326)         -- «Mi zona», null when not set
)
```

A trigger on `auth.users` after insert or update upserts the row when `is_anonymous` is false and keeps `email` equal to the confirmed email (`email_confirmed_at` not null). The migration backfills rows for existing accounts. A row exists only for accounts, so «has an account» is a join, and sqlc sees a normal table. Linking a guest (HU-21) is an `auth.users` update that flips `is_anonymous`, so the row appears then.

**Alternative rejected:** querying `auth.users` from Go with a hand-written query outside sqlc, or calling the Supabase Admin API for each email. The first breaks the "all SQL through sqlc" rule; the second adds a service key and a network call per email.

### 3. `notices` table and grouping

```
notices (
  id uuid pk, user_id uuid, report_id uuid references reports on delete cascade,
  kind text check (kind in ('aporte','status','comments','support','nearby')),
  count int not null default 1,         -- comments grouped, or affected count for support
  status report_status,                 -- for 'status'
  author_name text,                     -- public name of the aporte author, for 'aporte'
  distance_m int,                       -- meters from «Mi zona» to the report, for 'nearby', fixed at creation
  created_at, updated_at timestamptz, read_at timestamptz
)
unique index notices_open_group on notices (user_id, report_id, kind)
  where read_at is null and kind in ('comments','support')
index on (user_id, updated_at desc, id)
```

Grouped kinds upsert with `on conflict (user_id, report_id, kind) where read_at is null do update set count = …, updated_at = now()`. For comments `count = notices.count + 1`; for support `count = current affected count`. The `nearby` insert sets `distance_m = round(ST_Distance(zone, report.location))`. Reading sets `read_at`, which frees the slot so the next item starts a new notice.

### 4. Worker in `internal/notices`

`notices.RunWorker(ctx, repo, mailer, pusher, logger)` started from `main.go` like the embedding backfill. Every 10 s:

1. **Fan-out:** in one transaction, take up to 100 events `where processed_at is null order by id for update skip locked`. For each, compute recipients in SQL:
   - `aporte`, `status`: followers with a settings row, minus the actor → insert notice; for each with `email_enabled` and `email` not null, insert into `email_queue`.
   - `comment`: followers with a settings row, minus the actor → grouped upsert.
   - `support`: the report author only, if they follow, have a settings row and are not the actor → grouped upsert with the affected count.
   - `published`: rows with `nearby_enabled` and `ST_DWithin(zone, report.location, 300)`, minus the author → `nearby` notice.
   Mark the events processed. The created or updated notices are returned for step 2.
2. **Push:** after commit, for each returned notice whose kind is not `support` and whose user has `web_push_enabled`, send to each of their `push_subscriptions`. Payload `{ title: report title, body, url: "/reports/{id}?notice={noticeId}", tag }`, where `tag` is `comments-{reportId}` for comments (so the browser replaces it) and the notice id otherwise. A `404`/`410` from the push service deletes that subscription; other errors are logged and dropped (pushes are best-effort, the notice stays in Avisos).
3. **Email sweep** (every 60 s): pick `(user_id, report_id)` groups from `email_queue` where `sent_at is null and next_attempt_at <= now()` and (`max(created_at) < now() - 5 min` or `min(created_at) < now() - 15 min`), locked with `skip locked`. Send one email per group, then set `sent_at`; on failure bump `attempts` and set `next_attempt_at` with backoff (1, 5, 30 min; drop after 5 attempts, logged).

`for update skip locked` lets several API instances run the worker without double work. Events and sent emails older than 30 days are deleted by the same loop once a day.

### 5. Email (`internal/platform/mailer`)

SMTP client on `net/smtp` with STARTTLS when offered, configured by `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM`. Empty `SMTP_HOST` → `Configured() == false`: the worker skips the sweep and `email_queue` is not filled (logged once at start). Locally, `supabase/config.toml` exposes Mailpit's SMTP port (`smtp_port = 54325`), so `.env.example` points there.

Content: Spanish HTML and text parts from Go `html/template`, subject «Novedades de "<título>"». Body: one line per item («Nuevo aporte de Rosa», «Ahora está En atención»), the button «Ver el reporte» (`APP_PUBLICURL/reports/{id}`), and the footer «Dejar de recibir estos correos» (`APP_PUBLICURL/unsubscribe?token=…`). Headers `List-Unsubscribe: <API_PUBLICURL/email/unsubscribe?token=…>` and `List-Unsubscribe-Post: List-Unsubscribe=One-Click` (RFC 8058).

**Unsubscribe token:** `base64url(user_id ‖ HMAC-SHA256(EMAIL_UNSUBSCRIBESECRET, "unsubscribe:" ‖ user_id))`. Stateless, cannot be forged, carries no email. The API refuses to start with SMTP configured and an empty secret.

### 6. Web push (`internal/platform/webpush`)

Wraps `github.com/SherClockHolmes/webpush-go` with `WEBPUSH_PUBLICKEY`, `WEBPUSH_PRIVATEKEY`, `WEBPUSH_SUBJECT` (a `mailto:`). Empty keys → `Configured() == false`. The public key reaches the frontend through the settings response (`webPushKey`, null when not configured), so there is one source of truth and no frontend setting.

`push_subscriptions (endpoint text primary key, user_id, p256dh, auth, created_at)`. Registering an endpoint already stored for another user moves it (a shared browser now belongs to whoever subscribed last).

**Why VAPID web push and not a third-party service:** standard, free, no SDK in the frontend, works in Chrome, Firefox, Edge and Safari 16+ (iOS only as an installed app; see risks).

### 7. Contract: new `notices` module (`openapi/modules/notices.yaml`, tag `notices`)

| Operation | Path | Body / query | Answers |
|---|---|---|---|
| `followReport` | `PUT /reports/{id}/follow` | — | 204, 401, 404 |
| `unfollowReport` | `DELETE /reports/{id}/follow` | — | 204, 401, 404 |
| `listNotices` | `GET /me/notices` | `cursor`, `limit` 1–50 (20) | 200 `NoticePage`, 400, 401, 403 |
| `markNoticeRead` | `POST /me/notices/{id}/read` | — | 204, 401, 403, 404 |
| `getNotificationSettings` | `GET /me/notification-settings` | — | 200 `NotificationSettings`, 401, 403 |
| `updateNotificationSettings` | `PATCH /me/notification-settings` | `NotificationSettingsUpdate` | 200 `NotificationSettings`, 400, 401, 403 |
| `setZone` | `PUT /me/zone` | `Location` | 204, 400, 401, 403 |
| `clearZone` | `DELETE /me/zone` | — | 204, 401, 403 |
| `addPushSubscription` | `PUT /me/push-subscriptions` | `PushSubscription` | 204, 400, 401, 403 |
| `removePushSubscription` | `DELETE /me/push-subscriptions` | query `endpoint` | 204, 401, 403 |
| `unsubscribeEmail` | `POST /email/unsubscribe` | query `token` (any body ignored) | 204, 400; `security: []` |

Schemas (module-local):
- `Notice` `{ id, kind (aporte|status|comments|support|nearby), report { id, title, category (label), mine (bool, the caller published it) }, count (int), status (ReportStatus, nullable), authorName (nullable; aporte), distanceMeters (int, nullable; nearby), createdAt, updatedAt, read (bool) }`.
- `NoticePage` `{ items: Notice[], unreadCount (int), nextCursor (nullable) }`.
- `NotificationSettings` `{ emailEnabled, webPushEnabled, webPushAsked, nearbyEnabled (bool), zone (Location, nullable), hasEmail (bool), webPushKey (string, nullable) }`.
- `NotificationSettingsUpdate` `{ emailEnabled?, webPushEnabled?, webPushAsked?, nearbyEnabled? }` (all optional booleans, at least one).
- `PushSubscription` `{ endpoint (https URL, ≤ 2048), keys { p256dh, auth } }`.
- `Location` and `ReportStatus` are referenced from the `reports` module; if oapi-codegen needs them shared they move to `schemas/common.yaml`.

`reports.yaml`: `Report` gains required `following` (bool). The `notices` config generates `internal/notices/api/generated.go`. `403` for guests comes from the `Claims.Anonymous` flag in the service, as the guest-transfer claim does. The follow operations live in `notices` even though their path starts with `/reports`, since the tag decides the module.

### 8. Backend layout

- `internal/notices/`: `domain.go`, `dto.go`, `service.go` (follow, list, read, settings, zone, subscriptions, unsubscribe token check), `handler.go`, `worker.go`, `email.go` (templates), `repository/` (queries in `queries/notices.sql`, sqlc entry in `sqlc.yaml`), `Register(r, verifier, repo, ...)` mounted in `httpserver/routes.go`.
- `internal/reports`: `GetReport` adds `EXISTS (select 1 from report_follows …) AS following`. Reading another module's table in a subquery is the same pattern as `auth` writing reports' tables, noted in `backend/AGENTS.md`.
- `internal/auth/repository`: `MoveReportFollows` (`insert … select … on conflict do nothing` then delete the source rows) inside the claim transaction.
- `config.go`: `SMTP`, `WebPush`, `App.PublicURL`, `App.APIPublicURL`, `Email.UnsubscribeSecret`; `.env.example` documents them with local values.

### 9. Frontend

- **Service worker** `public/sw.js`: `push` → `showNotification(title, { body, tag, data: { url } })`; `notificationclick` → focus an open tab and navigate it, or open `url`. Registered by `plugins/push.client.ts` only when `serviceWorker` and `PushManager` exist.
- **`composables/useWebPush.ts`**: `supported`, `subscribe()` (`Notification.requestPermission()`, `pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: webPushKey })`, `addPushSubscription`, `PATCH webPushEnabled: true`), `unsubscribe()` (remove this browser's subscription, `PATCH webPushEnabled: false`).
- **First-follow dialog** (`components/WebPushPrompt.vue`, a `UModal`): opened after a successful publish, join, aporte or support when `session.isAccount`, `webPushKey` is set, `supported`, and `webPushAsked` is false. «Activar» → `subscribe()`; «Ahora no» → `PATCH webPushAsked: true`. Both answers set `webPushAsked`, except when `subscribe()` fails after the permission was granted (for example the browser's push service refuses): the dialog shows «No pudimos activar los avisos. Inténtalo desde Perfil.» and leaves `webPushAsked` false, so it is offered again at the next follow. Text: «Entérate al instante» / «Te avisaremos cuando un reporte que sigues tenga un aporte, cambie de estado o reciba comentarios. Puedes cambiarlo en Perfil.»
- **Report page:** a `UButton` «Seguir» / «Dejar de seguir» (icon bell / bell-off) for accounts next to «Aportar», with toasts «Te avisaremos de sus novedades.» / «Ya no recibirás avisos de este reporte.». If the URL has `?notice=`, mark it read and remove the query.
- **Avisos** (`pages/notices.vue`, from Figma `5592:4230` mobile and `5592:208594` PC): for accounts, an infinite list on `listNotices` (refetch on window focus), grouped by `updatedAt` under «Hoy», «Esta semana» and «Antes» (a group header only when it has rows). Each row: icon per kind, title, detail line, relative date, and a dot with an elevated background when unread. Titles: aporte «Nuevo aporte de {authorName}» (or «Nuevo aporte»); status «Tu reporte cambió de estado» when `report.mine`, otherwise «El reporte cambió de estado»; comments «Nuevo comentario» (count 1) or «{n} comentarios nuevos»; support «Ahora a {n} vecinos les afecta»; nearby «Nuevo reporte cerca de ti». Detail lines: report title for aporte, comments and support; «{title} · {status}» for status («Derivado» reads «Derivado a la entidad»); the report title for comments; «{category} · {distanceMeters} m» for nearby. Tap → `markNoticeRead` then `/reports/{id}`. No «Marcar leídos» button: the Figma draws it, the proposal leaves it out. On mount, if no zone, `navigator.permissions.query({ name: 'geolocation' })` is `granted`: get the position and `setZone`.
- **Avisos for guests:** same icon and layout as today. Title «Los avisos necesitan una cuenta»; text «Guarda tu cuenta con tu correo para recibir novedades de los reportes que sigues. No pierdes lo que publicaste.»; `UButton` «Guardar mi cuenta» → `/profile#guardar-cuenta` (the anchor the report page's invite already uses) and a neutral link button «Ya tengo cuenta» → `/login`. Signing in from a guest session already moves the guest's activity (`account-login`).
- **Perfil «Ajustes»** (from Figma `5592:4294`): `USwitch`es for the three settings (web notifications hidden when `webPushKey` is null or the browser lacks support; disabled with a note when the browser permission is `denied`; «Avisos por correo» disabled with «Tu cuenta no tiene correo» when `hasEmail` is false), and «Mi zona» with `ReportLocationMap` editable, «Usar mi ubicación actual», «Guardar» and «Quitar».
- **`/unsubscribe`** page: public in `auth.global.ts` (no session needed, no redirect); calls `unsubscribeEmail` with the token and shows «Ya no te enviaremos avisos por correo. Puedes volver a activarlos en Perfil.», or «Este enlace no funciona.» on 400.

## Risks / Trade-offs

- [Triggers hide logic from the Go code] → Each trigger is short and commented in the migration, `backend/AGENTS.md` lists them, and repository tests assert follows and events after inserts.
- [`auth.users` trigger depends on Supabase internals] → Uses only stable columns (`id`, `email`, `email_confirmed_at`, `is_anonymous`); covered by a database test that links an email to an anonymous user.
- [Web push on iOS needs the app installed on the home screen] → The dialog and the switch only show when the browser supports push; iOS Safari in a tab does not, so nothing is promised there.
- [Notices lag up to ~10 s and emails 5–15 min] → Accepted; HU-24 asks for grouping, and Avisos refetches on focus.
- [A busy report creates many notices per event] → Fan-out is one `INSERT … SELECT` per event; neighborhoods have hundreds of followers at most.
- [Email deliverability (SPF/DKIM)] → Use a transactional SMTP provider in production; documented in `README.md`.
- [Unsubscribe token never expires] → It can only turn emails off, which the account can undo in Perfil. Rotating the secret invalidates old links.

## Migration Plan

1. Apply `add-report-comments` first.
2. Deploy the migration (tables, triggers, backfill of `notification_settings` for existing accounts).
3. Configure `SMTP_*`, `EMAIL_UNSUBSCRIBESECRET`, `WEBPUSH_*` (generate VAPID keys once, e.g. with `npx web-push generate-vapid-keys`), `APP_PUBLICURL`, `API_PUBLICURL`.
4. Deploy the API (the worker starts with it), then the frontend (with `public/sw.js`).

Rollback: deploy the previous API and frontend. Triggers keep filling `report_follows` and `report_events` harmlessly; a later migration can drop them. Browsers with a subscription stop receiving pushes once the API no longer sends them.

## Open Questions

- Exact copy and layout of the «Ajustes» block and the Avisos rows: read Figma `5592:4294` and the Avisos «Con cuenta» frame during apply (ask for the frame links).
