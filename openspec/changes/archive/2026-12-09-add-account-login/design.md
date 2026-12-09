# Design

## Context

See proposal.md for why. The current state that shapes the approach:

- **Frontend session.**
  - `stores/session.ts` wraps one supabase-js client (`composables/useSupabase.ts`, default options, so the auth flow is implicit and `detectSessionInUrl` is on). It exposes `isAuthenticated`, `isAnonymous`, `userId`, `accessToken`, `initialize()` and `signInAsGuest()`, and follows `onAuthStateChange`.
  - `middleware/auth.global.ts` sends anyone without a session to `/welcome`, and sends anyone with a session away from it.
  - `plugins/api.ts` signs every API request with the store's current access token.
  - `welcome.vue`'s «Ya tengo una cuenta» shows a «Próximamente» toast, and `profile.vue` is `<ComingSoon />`.
- **Author names.** `components/ReportAuthorNameField.vue` shows «Mostrar mi nombre o apodo» only when `is_anonymous` is true, and renders nothing otherwise. Its comment says «a registered user's name arrives with accounts». `ReportStepReview.vue` and `ReportJoin.vue` both use it, and send `authorName` only when the switch is on and the name is not blank. The publish (`POST /reports`) and aporte (`POST /reports/{id}/contributions`) operations already take an optional `authorName` of up to 40 characters.
- **Backend.**
  - `internal/platform/auth` verifies Supabase JWTs and puts `Claims{UserID, IsAnonymous}` in the context.
  - The `auth` module serves only `GET /me` and has no repository. `Register(r, verifier)` takes no database.
  - `reports.author_id`, `report_contributions.author_id` and `report_supports.user_id` all reference `auth.users(id)`. `report_supports` has the primary key `(report_id, user_id)`, and an author never has a support row: the affected count is the author plus the support rows.
- **Supabase** (`supabase/config.toml`):
  - Anonymous sign-ins and email sign-up are enabled, `enable_confirmations = false`, and local email goes to the `[local_smtp]` inbox.
  - `site_url` is `http://127.0.0.1:3000`. There is no Google provider and no callback redirect URL.
  - `enable_manual_linking = false`.
- **Figma** (mobile page):
  - `00b · Iniciar sesión` (`5614:207594`)
  - `08b · Reportar: revisar, con cuenta` (`5569:2207`)
  - `10b · Sumarte a este reporte (con cuenta)` (`5591:2244`)
  - `13 · Perfil` (`5514:1838`) and `13 · Perfil · con cuenta` (`5592:4294`)

  The PC page has the same frames. The note on 00b reads «Enlace mágico o Google con Supabase Auth. Lo publicado como invitado pasa a la cuenta.».

## Goals / Non-Goals

**Goals:**
- Keep sign-in, sign-up and sessions entirely in Supabase Auth. The API keeps no login endpoint, as `api-authentication` requires.
- Make the guest-to-account move safe: only the device that held the anonymous session can move its data, only once, and atomically.
- Publishing and joining need no API change.

**Non-Goals:**
- Linking an email to the anonymous user so that its user id stays the same (HU-21). Sign-in here always ends in the account's own user id, and the data moves to it.
- Deleting the anonymous `auth.users` row left behind after a move.
- PKCE, and links opened on another device. The anonymous session's data only moves when the link is opened on the device that holds it.
- Perfil sections other than the identity header and the sign-in/sign-out action.

## Decisions

### 1. Contract (`openapi/modules/auth.yaml`, tag `auth`)

**`createGuestTransfer` — `POST /me/guest-transfers`.**
- No body.
- `201` → `GuestTransfer` `{ ticket (string), expiresAt (date-time) }`.
- `403` (text) when the caller has an account, and common `401`.

**`claimGuestTransfer` — `POST /me/guest-transfers/claim`.**
- Body: JSON `ClaimGuestTransferRequest` `{ ticket (string, required, maxLength 128) }`.
- `204` on success.
- `400` (text) for a malformed body, `403` (text) when the caller is anonymous, `404` (text) for an unknown, used or expired ticket, and common `401`.

The root `openapi/openapi.yaml` references both paths. `GuestTransfer` and `ClaimGuestTransferRequest` stay in `auth.yaml`, since only this module uses them. `GET /me` does not change: the app reads the email and the name from the Supabase session, not from the API.

**Why `/me/...`:** the ticket belongs to the caller's own session, like `/me`. The alternative `POST /reports/claim` would put an identity concern in the reports module.

### 2. Database (`supabase/migrations/<ts>_add_guest_transfers.sql`)

```sql
create table public.guest_transfers (
  token_hash bytea primary key,           -- sha256 of the ticket; the ticket itself is never stored
  user_id uuid not null references auth.users (id) on delete cascade,
  expires_at timestamptz not null,
  used_at timestamptz
);
create index guest_transfers_expires_at_idx on public.guest_transfers (expires_at);
alter table public.guest_transfers enable row level security;  -- no policies: only the API (service connection) touches it
```

### 3. Ticket, not the old token

When the sign-in finishes, the device holds only the account session. The anonymous session was replaced when supabase-js read the link or the OAuth redirect. The API needs proof that the caller controlled that anonymous user.

- **Chosen:** before starting the sign-in, the app calls `createGuestTransfer` with the anonymous token. The API returns 32 random bytes as base64url and stores their sha256 with an expiry one hour later, which matches the magic link's default `otp_expiry` of 3600 s. The app keeps `{ ticket, expiresAt }` in `localStorage` under `pv.guestTransfer`. After the sign-in, it calls `claimGuestTransfer` with the account token.
- **Alternative rejected:** saving the anonymous access token and sending it with the claim. It expires in 1 hour and cannot be refreshed once supabase-js drops the session. Saving the refresh token instead would keep a long-lived credential in storage, and the API cannot verify it without calling Supabase.
- **Alternative rejected:** `linkIdentity`/`updateUser` on the anonymous user, so the user id stays the same. It fails when the email or Google identity already has an account, which is the main case of «Iniciar sesión». It also needs manual linking, which is HU-21's subject.

The ticket is a bearer secret. It is single-use, short-lived, stored hashed, and only moves data toward the account that claims it, never away from an account.

**The database owns the clock.** Postgres both sets the expiry (`now() + interval '1 hour'` in the insert) and checks it (`expires_at > now()` in the claim), so a clock difference between the API server and the database cannot make a ticket last more or less than one hour. The API never computes the expiry: it returns to the app the `expires_at` the insert returned. The app uses that value only to skip and drop a ticket it knows has expired. The API never reads it back from the client, so editing it in the browser changes nothing.

### 4. Backend: the `auth` module

- **`internal/auth/repository/`** is a new sqlc entry in `sqlc.yaml` (queries in `repository/queries/auth.sql`, output in `repository/sqlc`). `PgRepository` provides:
  - `CreateTransfer(ctx, hash, userID) (expiresAt time.Time, error)`. It runs `insert into guest_transfers (token_hash, user_id, expires_at) values ($1, $2, now() + interval '1 hour') returning expires_at` (§3). It first deletes rows that expired more than a day ago, so the table stays small without a job. That cleanup does not affect security, which relies only on the check in the claim.
  - `ClaimTransfer(ctx, hash, target)`, which runs in one `pgx.BeginFunc` transaction:
    1. `update guest_transfers set used_at = now() where token_hash = $1 and used_at is null and expires_at > now() returning user_id`. No row means `ErrTransferNotFound`. This single statement checks that the ticket exists, is unused and has not expired, and marks it used. Two simultaneous claims of the same ticket therefore cannot both succeed: the second waits for the first one's row lock and then finds `used_at` set.
    2. If `source = target`, stop. The transaction commits, and only `used_at` changes.
    3. `delete from report_supports s where s.user_id = $source and (exists (select 1 from report_supports t where t.report_id = s.report_id and t.user_id = $target) or exists (select 1 from reports r where r.id = s.report_id and r.author_id = $target))`. This drops guest support that would duplicate the account's support or authorship.
    4. `delete from report_supports s using reports r where r.id = s.report_id and r.author_id = $source and s.user_id = $target`. The account becomes the author, so its own support row goes.
    5. `update report_supports set user_id = $target where user_id = $source`.
    6. `update reports set author_id = $target where author_id = $source`.
    7. `update report_contributions set author_id = $target where author_id = $source`.

    Any error rolls back everything, including `used_at`, so the ticket can be claimed again (spec «Nothing half-moved»).
- **Service** (`service.go`):
  - It defines the `Repository` interface it consumes, following the consumer-side interface rule.
  - It adds `CreateGuestTransfer(ctx) (GuestTransferDTO, error)` and `ClaimGuestTransfer(ctx, ticket string) error`, which hashes the ticket and calls the repository.
  - New errors: `ErrHasAccount` (→ 403 on create), `ErrAnonymousCaller` (→ 403 on claim), `ErrTransferNotFound` (→ 404) and `ErrInvalidTicket` (empty or longer than 128 characters → 400).
  - It keeps `Me`.
- **Handler.** It only maps types and errors. `Register(r, verifier, repo Repository)`, and `httpserver` passes `authrepo.NewPgRepository(db)`.
- **Why the auth module writes report tables:** the move must be one transaction with the ticket consumption, and `reports.Repository` has no transaction-sharing API. The alternative was for `reports` to expose `TransferOwnership(tx, ...)`. It would need a shared transaction abstraction across modules for this single use. The SQL is documented as owned by `auth` and is covered by its tests.

### 5. Frontend: sign-in flow

- **Session store** (`stores/session.ts`) adds:
  - `isAccount` (`isAuthenticated && !isAnonymous`), `email`, and `accountName`. The name is the trimmed `user_metadata.display_name`, else `full_name`, else `name`, cut to 40 characters; empty means it has none.
  - `requestEmailLink(email)` → `signInWithOtp({ email, options: { emailRedirectTo: origin + '/auth/callback', shouldCreateUser: true } })`.
  - `signInWithGoogle()` → `signInWithOAuth({ provider: 'google', options: { redirectTo: origin + '/auth/callback' } })`.
  - `saveAccountName(name)` → `updateUser({ data: { display_name } })`.
  - `signOut()`.

  Before `requestEmailLink` or `signInWithGoogle`, `prepareGuestTransfer()` runs when the session is anonymous. It calls `createGuestTransfer` and stores the ticket. If that fails, sign-in still goes ahead and nothing is moved. Better to let the neighbor in than to block them.
- **`/login`** (`pages/login.vue`, `blank` layout, Figma 00b):
  - It validates the email with the same Zod/UForm pattern as the report steps.
  - On success it replaces the form with «Te enviamos un enlace a <correo>. Ábrelo en este celular para entrar.» and «Usar otro correo».
  - The back button uses `router.back()`, or `/welcome` when there is no history.
  - Supabase's 429 and network errors become Spanish messages.
  - «Continuar con Google» is `components/GoogleSignInButton.vue`, which follows [Google's sign-in branding guidelines](https://developers.google.com/identity/branding-guidelines) rather than Figma's plain outline button, at the product owner's request. It has the unmodified "G" logo, Roboto Medium 14/20 and a height of 40 px. Light: `#FFFFFF` background, `#747775` border, `#1F1F1F` text. Dark: `#131314` background, `#8E918F` border, `#E3E3E3` text. At full width the logo stays on the left and the text is centered.
- **`/auth/callback`** (`pages/auth/callback.vue`, `blank` layout):
  - It waits for `session.initialize()`. supabase-js has already read the hash or the `?error=` parameters.
  - If the URL carries `error`/`error_description`, or no account session resulted, it shows «Este enlace ya no funciona» with «Pedir otro enlace» (→ `/login`). The previous session in the store, if any, stays untouched.
  - Otherwise, if `pv.guestTransfer` exists and has not expired, it calls `claimGuestTransfer`. On 204 or 404 it removes the ticket. On a network or 5xx error it keeps the ticket and shows a toast that the guest reports could not be moved. The store retries the claim once on the next `initialize()` while the ticket is still valid.
  - Then, if `accountName` is empty, it shows the step «¿Cómo quieres aparecer?» (UInput, 1–40 characters, «Guardar»). Otherwise it calls `navigateTo('/', { replace: true })`.
  - After a claim, it invalidates the TanStack Query cache, because support states and authorship changed.
- **Middleware** (`auth.global.ts`):
  - `/login` and `/auth/callback` are public.
  - Without a session: `/welcome`, `/login` and `/auth/callback` are allowed, and anything else redirects to `/welcome`, as today.
  - With an account session: `/welcome` and `/login` redirect to `/`.
  - With an anonymous session: `/welcome` redirects to `/`, as today, and `/login` is allowed.
  - `/auth/callback` is always allowed, since it decides for itself.
- **Welcome.** «Ya tengo una cuenta» calls `navigateTo('/login')`. The «Próximamente» toast goes away.
- **Sign out.** `signOut()` calls `supabase.auth.signOut({ scope: 'local' })`, `queryClient.clear()` and `useReportDraftStore().reset()`, removes `pv.guestTransfer`, then calls `navigateTo('/welcome')`. `scope: 'local'` ends only this device's session, which matches «end their session on this device».

### 6. Frontend: account name on Revisar and Sumarte

`ReportAuthorNameField.vue` becomes the single place for the choice. Its v-models stay the same (`showName`, `name`):

- **Without an account** it works as today.
- **With an account** (Figma 08b/10b), it renders the avatar, `accountName`, the helper text and a USwitch bound to an `anonymous` ref. The labels come from a prop, `context: 'report' | 'join'`:
  - `report`: «Reportar como anónimo», «Se publica con los datos de tu cuenta.», «Tu nombre no se mostrará en el reporte.»
  - `join`: «Sumarme como anónimo», «Te sumas con los datos de tu cuenta.», «Tu nombre no se mostrará en este reporte.»

  It keeps the parents' contract by writing `showName = !anonymous` and `name = accountName`. `ReportStepReview` and `ReportJoin` therefore keep sending `authorName` only when `showName` is on and the name is not blank, with no other logic change. The parents' «Vecino anónimo» preview text keeps working.
- The draft store persists `authorName` across reloads. For an account, the field rewrites it from `accountName` on mount, so a name typed earlier as a guest does not leak in.

### 7. Perfil (`pages/profile.vue`)

It replaces `<ComingSoon />` with the header from Figma 13, using `UAvatar` with the `i-lucide-user` icon and the name or «Vecino anónimo», with the subtitle «<correo> · cuenta guardada» or «Sesión solo en este celular». Below it:
- with an account: «Cerrar sesión», an outline primary block `UButton`;
- without one: «Iniciar sesión» (→ `/login`).

### 8. Supabase configuration

- `[auth] additional_redirect_urls` adds `http://127.0.0.1:3000/auth/callback` and `http://localhost:3000/auth/callback`.
- New `[auth.external.google]` with `enabled = true`, `client_id = "env(SUPABASE_AUTH_EXTERNAL_GOOGLE_CLIENT_ID)"`, `secret = "env(SUPABASE_AUTH_EXTERNAL_GOOGLE_SECRET)"` and `skip_nonce_check = false`.
- The values go in `supabase/.env`. It is already ignored by git and is documented in a new `supabase/.env.example`.
- The production project gets the same settings in its dashboard, and the README notes this.

### 9. Sign-in email

**Template.** Supabase Auth sends the email and our code takes no part. Its default template is in English («Your sign-in link»), and the spec requires Spanish.
- `supabase/templates/magic_link.html` is a short HTML email in Spanish with inline styles, since email clients ignore stylesheets. It has the Punto Vecinal name, a button «Entrar a Punto Vecinal» pointing to `{{ .ConfirmationURL }}`, a plain copy of the link, «El enlace sirve una sola vez y vence en 1 hora.», and «Si no pediste este correo, puedes ignorarlo.».
- `config.toml` gains `[auth.email.template.magic_link]` and `[auth.email.template.confirmation]`, both with the subject «Tu enlace para entrar a Punto Vecinal» and that same file. Supabase uses `confirmation` instead of `magic_link` when the link creates a user and confirmations are on. Pointing both at the same file keeps the email identical whichever one Supabase picks.

**Production provider: Brevo, through custom SMTP.** In production the default email service only sends 2 emails per hour, and only to members of the project's organization. Since June 2026 it also stops free-tier projects from editing templates. So both real neighbors and the Spanish template need a provider of our own.
- **Chosen:** Brevo's free plan (300 emails per day once the account is approved), set up as custom SMTP in the dashboard. It needs only a verified single sender, such as a project Gmail address, so no domain has to be bought. There is no code and nothing to host.
- **Alternative rejected:** Resend's free plan. It needs a verified domain to send to anyone, which costs money.
- **Alternative rejected:** the Send Email Hook with an HTTP API. It needs an Edge Function to write and run, for the same provider.

The README lists the steps:
1. create the Brevo account and verify the sender;
2. copy its SMTP host, port, login and key into Authentication › SMTP Settings, with the sender name «Punto Vecinal»;
3. paste the template and the subject into Authentication › Email Templates, under «Magic link» and «Confirm signup»;
4. raise the 30-per-hour default in Authentication › Rate Limits.

Local development keeps the CLI's inbox and needs no provider.

## Risks / Trade-offs

- **[Link opened in another browser or device] → nothing moves.** The ticket lives in the original browser's storage, so the guest data stays with the anonymous user. The sign-in screen's success message tells the neighbor to open the link on the same phone, and `account-login` scopes the move to «on this device».
- **[A leaked ticket] → someone with an account could take the guest's reports within one hour.** The ticket lives only in that device's storage, is never in a URL, is single-use and is stored hashed. Its holder already has the same access as the anonymous session.
- **[Ticket spam] → rows in `guest_transfers`.** Each call needs a valid anonymous token, and Supabase rate-limits anonymous sign-ins (30 per hour per IP). Expired rows are deleted on insert.
- **[Moving data changes rate-limit windows] → after a move, the account counts the guest's recent reports and aportes toward the limits of 5 reports and 10 aportes per 10 minutes.** This is acceptable: it is the same person.
- **[A supabase-js error on the callback replaces the stored session] → the guest could lose their session.** In supabase-js v2, a failed `detectSessionInUrl` does not remove the stored session. Task 5.3 checks that on a real expired link.
- **[A Brevo email sent from a Gmail address lands in spam more often than mail from an own domain] → neighbors may not find the link.** The «Te enviamos un enlace…» state could later mention the spam folder. If it becomes a problem, a cheap domain verified in Brevo fixes it, at a cost.
- **[Brevo's free limits change, or approval takes time] → no emails in production until the account is approved.** Set it up before the pilot, and check the plan's limits on Brevo's pricing page then.
- **[The account name lives in user metadata, which the user can edit] → a name of their choice.** This is not a new risk: guests already choose any name, and the API keeps validating 1–40 characters.

## Migration Plan

1. Apply the migration (`guest_transfers`). It is additive, with no backfill.
2. Deploy the backend. The new operations are unused until the frontend ships.
3. Configure Google and the redirect URLs in the production Supabase project, then deploy the frontend.

To roll back, deploy the previous frontend: «Ya tengo una cuenta» goes back to «Próximamente», and the table can stay. Accounts created in the meantime keep working with any later sign-in release.

## Deferred

- The Avisos page says «La creación de cuentas estará disponible próximamente.», which becomes outdated once this ships. The product owner decided to change it in the notices story, not here.
