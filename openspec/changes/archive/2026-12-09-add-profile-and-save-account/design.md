# Design

## Context

See proposal.md for why. The current state that shapes the approach:

- **Session store** (`frontend/app/stores/session.ts`):
  - `accountName` reads `user_metadata.display_name`, else `full_name`, else `name`, and is empty for a guest. `saveAccountName(name)` calls `updateUser({ data: { display_name } })` and reloads the session.
  - `requestEmailLink` and `signInWithGoogle` keep a guest transfer ticket (`pv.guestTransfer`) before leaving the guest session. `/auth/callback` claims it after the sign-in and asks «¿Cómo quieres aparecer?» when `accountName` is empty.
- **Perfil** (`pages/profile.vue`) shows only the header and «Iniciar sesión» / «Cerrar sesión».
- **Author name field** (`components/ReportAuthorNameField.vue`) is shared by Revisar (`ReportStepReview.vue`) and Sumarte (`ReportJoin.vue`). For a guest it shows «Mostrar mi nombre o apodo» and an input bound to the parent's `name`. `ReportJoin` turns the switch on at start when it gets a non-empty `initialName` (the name the guest typed in the draft).
- **After publishing or joining**, `ReportStepReview.vue` and `useJoinReport.ts` navigate to `/reports/{id}` and show a toast. Nothing tells the report page how the neighbor got there.
- **Backend:** `reports.author_id` records who published each report, anonymous or not. The feed query `ListReports` paginates with a `(created_at, id)` cursor. `GET /me` and the guest transfer live in the `auth` module.
- **Supabase** (`supabase/config.toml`): `double_confirm_changes = true`, `enable_confirmations = false`, `otp_expiry = 3600`. Only the `magic_link` and `confirmation` templates are customized, so the email-change email is Supabase's default English one.
- **Figma** (mobile page): `13 · Perfil` (`5514:1838`), `13 · Perfil · con cuenta` (`5592:4294`), `09 · Publicado (detalle con aviso)` (`5513:1804`), `11 · Te sumaste (detalle con aviso)` (`5551:2110`). The PC page has the same frames.

## Goals / Non-Goals

**Goals:**
- Save a guest as an account without moving any data: the user id stays the same.
- One saved name per neighbor, guest or account, stored where the account name already lives.
- `GET /me/reports` is the only API change.

**Non-Goals:**
- The «Ajustes» section of `13 · Perfil · con cuenta` (email and web notifications, nearby reports, reference location). Those belong to the notification stories.
- Saving the account with Google from Perfil. Figma and HU-21 only offer email.
- Changing the email of an account that already has one.
- Hiding or deleting one's own reports from Perfil.
- The outdated sentence on the Avisos page about accounts (already deferred to the notices story).

## Decisions

### 1. Contract: `listMyReports` (`openapi/modules/reports.yaml`, tag `reports`)

**`listMyReports` — `GET /me/reports`.**
- Query: `cursor` (string, optional) and `limit` (integer 1–50, default 20), same descriptions as `listReports`.
- `200` → `MyReportPage` `{ items: MyReport[], total (integer ≥ 0), nextCursor (string, nullable) }`.
- `MyReport` `{ id (uuid), title (string), status (ReportStatus), createdAt (date-time) }`.
- `400` (text) for a malformed cursor or limit, as `listReports` does, and common `401`.

The root `openapi/openapi.yaml` references the path from `reports.yaml`. Both schemas stay in `reports.yaml`, since only this module uses them.

**Why in `reports`, under `/me/`:** the data is the `reports` table and the item reuses `ReportStatus`; the path says it is the caller's own, like `/me/guest-transfers`. The alternative, a `mine=true` filter on `GET /reports`, would mix a private view into the public feed, and its items carry cover photos and counts Perfil does not show.

**Why a separate small item and a `total`:** Perfil shows only title and status (Figma 13) and the heading «Mis reportes · N» needs the count before every page is loaded. Signing photo links for a list that never shows them would be wasted work.

### 2. Backend

- **Queries** (`internal/reports/repository/queries/reports.sql`):
  - `ListMyReports :many`: `select id, title, status, created_at from reports where author_id = @author_id and (cursor condition as in ListReports) order by created_at desc, id desc limit @row_limit`.
  - `CountMyReports :one`: `select count(*)::int from reports where author_id = @author_id`.
  - The existing index `reports_author_id_created_at_idx` on `(author_id, created_at desc)` serves both, so there is no migration. `id` only breaks ties between reports of the same author in the same microsecond.
- **Repository:** `ListMyReports(ctx, authorID, after *Cursor, limit)` returns the module's own `MyReport` model from `domain.go`; `CountMyReports(ctx, authorID)`.
- **Service:** `ListMyReports(ctx, MyReportsQueryDTO) (MyReportPageDTO, error)`. It takes the caller id from `auth.ClaimsFrom`, reuses the feed's cursor encoding and limit validation, asks for `limit + 1` rows to know whether there is a next page, and counts in the same call. The `Repository` interface in `service.go` gains the two methods.
- **Handler:** maps the DTO to the generated types; errors as in `ListReports`.

### 3. One saved name for any session

The name is stored in Supabase `user_metadata.display_name` for guests too: `updateUser({ data })` works on an anonymous user, needs no API change, and survives linking because the user stays the same. This is what lets a guest's saved name become the account name without asking again (spec `account-linking`, «Name saved as a guest»).

Session store changes:
- `savedName`: the trimmed `display_name` (else `full_name`, else `name`), cut to 40 characters, for **any** session. `accountName` becomes `isAccount ? savedName : ''`, so every current caller keeps its behavior.
- `saveAccountName` is renamed `saveName`, with the same body, and also used by `/auth/callback`.

**Alternative rejected:** storing the guest name in `localStorage`. It would be lost by exactly the action HU-21 protects against, and would not follow the neighbor after linking.

### 4. Saved name on Revisar and Sumarte

In `ReportAuthorNameField.vue`, for a guest: when `showName` turns on and `name` is blank, set `name = session.savedName`. The switch still starts off (HU-11), and the field stays editable. `ReportJoin`'s existing `initialName` behavior is unchanged: it only carries what was typed in the draft. With an account nothing changes: the field already follows `accountName`, which Perfil can now change.

### 5. Linking the email (HU-21)

- **Store:** `linkEmail(address)` calls `supabase.auth.updateUser({ email: address }, { emailRedirectTo: origin + '/auth/callback' })`. Before that it removes any stored `pv.guestTransfer`, so a stale ticket from an unfinished sign-in is not claimed when the link returns. Supabase sends the confirmation only to the new address, since an anonymous user has no old one.
- **Confirmations must be on.** With `enable_confirmations = false`, Supabase (GoTrue) sets the email on an anonymous user at once, without sending anything, so a guest could take an address they do not own. This change sets `enable_confirmations = true` in `supabase/config.toml` (and «Confirm email» stays on in production, its default). Checked on the local stack: the guest stays anonymous with `new_email` set until the link is opened, a reused link returns `otp_expired`, and a sign-in link for a new email still arrives with the Spanish `confirmation` template, which is the same file as `magic_link`.
- **Email in use:** Supabase answers `422` with the error code `email_exists`. The store throws a typed `EmailInUseError`, and the card shows «Ese correo ya tiene una cuenta.» with «Iniciar sesión» → `/login?email=<address>`. `login.vue` reads `email` from the query to fill «Correo». From there the existing sign-in keeps a transfer ticket and moves the guest's activity, as `account-login` defines.
- **Other errors:** 429 and network errors give the same Spanish messages as the sign-in screen.
- **Return:** the link lands on `/auth/callback`. supabase-js reads the tokens from the URL, the user is no longer anonymous, so `session.isAccount` is true. `claimPendingTransfer` finds no ticket and returns `none`. The callback then asks for a name only if `savedName` is empty. An invalid or expired link already shows «Este enlace ya no funciona» and keeps the stored guest session. The «Pedir otro enlace» button there goes to `/login`; for a failed link, that is acceptable (signing in with the same email also creates the account and moves the guest's data).
- **Link opened on another device:** that device gets the account session. The original device still holds the guest tokens of the same user; on its next token refresh the session reports `is_anonymous = false` and the app shows the account. Nothing has to move, so this case needs no extra code.

**Why `updateUser` and not the sign-in flow:** the sign-in flow creates a different user and moves data by ticket. Linking keeps the user id, so authorship, support and aportes need no transaction, and the confirmation works from any device. This was deferred to HU-21 in the `add-account-login` design.

**Alternative rejected:** `linkIdentity` with an email OTP. It needs `enable_manual_linking`, which this change does not need otherwise.

### 6. Perfil (`pages/profile.vue`)

From top to bottom, as in Figma 13:
- The header, as today. For an account it uses `accountName`, so it follows a saved change.
- **«Nombre o apodo»:** a `UForm` with `UInput` (max 40) prefilled with `savedName`, and a «Guardar» button that appears when the value differs from `savedName`. It calls `saveName`. Blank → «Escribe tu nombre o apodo.»; failure → «No pudimos guardar tu nombre. Inténtalo de nuevo.».
- **Guest:** «Iniciar sesión» (as today), then the card «Guarda tu cuenta» (`components/SaveAccountCard.vue`, a `UCard` with the email `UInput` (`i-lucide-mail`, placeholder «tu@correo.com») and «Enviar enlace»). It has the id `guardar-cuenta`. After sending it shows «Te enviamos un enlace a <correo>. Ábrelo para guardar tu cuenta.» and «Usar otro correo».
- **«Mis reportes · N»:** `useInfiniteQuery` over `listMyReports`. Each row is a `NuxtLink` to `/reports/{id}` with the title, the status badge already used by report cards, and a chevron. «Ver más» loads the next page while `nextCursor` is set. Empty: «Todavía no publicaste reportes.». Error: «No pudimos cargar tus reportes.» with «Reintentar».
- **Account:** «Cerrar sesión» at the bottom, as today.

After publishing, `ReportStepReview.vue` also invalidates `listMyReports`. After a guest move, the callback already invalidates every query.

### 7. Invitation on the report page

- A small client-only state, `composables/useSaveAccountInvite.ts` (a `useState` holding `{ reportId, kind: 'published' | 'joined' } | null`). `ReportStepReview.vue` and `useJoinReport.ts` set it before navigating to the report, only when `session.isAnonymous`.
- The report page reads it on mount. If `reportId` matches, it shows the `UAlert` (neutral, subtle, `i-lucide-bell`, closable) above the photos with the title for `kind` and the action «Guardar con correo» → `/profile#guardar-cuenta`, then clears the state. A reload starts with empty state, so the notice is not shown again.
- Perfil scrolls to `#guardar-cuenta` and focuses its email field when the hash is present.

**Alternative rejected:** a query parameter such as `?published=1`. It survives a reload and a shared link, which the spec forbids.

### 8. Spanish email-change template

- `supabase/templates/save_account.html`: same structure and inline styles as `magic_link.html`, with «Guardar mi cuenta» pointing to `{{ .ConfirmationURL }}`, a plain copy of the link, «El enlace sirve una sola vez y vence en 1 hora.» and «Si no pediste este correo, puedes ignorarlo.».
- `config.toml` gains `[auth.email.template.email_change]` with the subject «Guarda tu cuenta de Punto Vecinal» and that file. The README adds the template under «Change email address» in the production dashboard.
- This template is also what an account would get if it ever changed its email. The app offers no way to do that (Non-Goals), so the wording can be about saving the account.

## Risks / Trade-offs

- **[The email-change link may not return a session in the implicit flow on some Supabase version] → the guest would not see the account until the next token refresh.** Task 6.3 checks it on the local stack. If it does not, the callback calls `refreshSession()` when it finds an anonymous session and no error in the URL.
- **[`user_metadata` is editable by the user] → a guest can store any name there.** Not new: guests already choose any name on each report, and the API keeps validating 1–40 characters on what is published.
- **[A guest links an email they do not control] → nothing happens until the link is confirmed.** The guest stays a guest.
- **[The default rate limit for emails] → a guest who asks several times may get 429.** The card shows the Spanish «try again later» message; production raises the limit as for sign-in links.
- **[Brevo sends from a Gmail sender] → the email may land in spam.** Same as sign-in links; the card's message could later mention the spam folder.

## Migration Plan

1. Deploy the backend (`GET /me/reports`). Unused until the frontend ships. No migration.
2. In the production Supabase project, check that «Confirm email» is on, and configure the `email_change` template and subject.
3. Deploy the frontend.

Rollback: deploy the previous frontend. Accounts saved in the meantime are normal email accounts and keep working; names saved by guests stay in metadata and are harmless.
