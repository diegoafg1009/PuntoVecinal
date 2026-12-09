# Tasks

## 1. Contract

- [x] 1.1 [backend] Update `openapi/modules/auth.yaml` as design.md §1 describes.
  - Add `createGuestTransfer` (`POST /me/guest-transfers`) and `claimGuestTransfer` (`POST /me/guest-transfers/claim`), tag `auth`.
  - Add the schemas `GuestTransfer` and `ClaimGuestTransferRequest`, and the `400`, `403` and `404` text responses.
  - Reference both paths from `openapi/openapi.yaml`.

  Verify that `make bundle` (from `backend/`) succeeds and that the bundle has both operations.
- [x] 1.2 [backend] Run `make generate-api` from `backend/`. Verify that the `auth` `StrictServerInterface` has `CreateGuestTransfer` and `ClaimGuestTransfer`, and that `go build ./...` fails only because `Handler` does not implement them yet.

## 2. Database and queries

- [x] 2.1 [db] Add the migration from design.md §2 (`make migration-new name=add_guest_transfers`). Run `make db-reset` and `make db-lint`, and check that both pass.
- [x] 2.2 [backend] Add the `auth` entry to `sqlc.yaml`, with queries in `internal/auth/repository/queries/auth.sql` and output in `internal/auth/repository/sqlc`. Write the queries for the ticket insert (which also deletes rows that expired more than a day ago), the ticket consumption, and the five move statements of design.md §4. Run `go tool sqlc generate`. Verify that every query is generated and that a second run leaves `git status` unchanged.

## 3. Backend

- [x] 3.1 [backend] Add `internal/auth/repository/repository.go` with `PgRepository`: `CreateTransfer`, which lets Postgres set the expiry and returns it (design.md §3–§4), and `ClaimTransfer` in one `pgx.BeginFunc` transaction, in the order of design.md §4, with an early stop when source and target are the same. Verify with tests against the local database (`make db-reset`), following the existing database tests if any, or behind the same build tag or skip they use:
  - Two users, A anonymous and B, with these fixtures: a report authored by A that B supports; a report authored by B that A supports; a report both support; and an aporte by A.
  - After the claim:
    - B is the author of A's report and has no support row on it;
    - A's support on B's report is gone;
    - the report both supported has exactly one row, B's;
    - the aporte belongs to B;
    - the affected counts are as the `account-login` scenarios state.
  - `CreateTransfer` returns an expiry one hour after the database's `now()`, within a second.
  - A second claim of the same ticket → `ErrTransferNotFound`.
  - Expiry, without waiting an hour: create a ticket, move its `expires_at` one second into the past with SQL, and claim it → `ErrTransferNotFound` with nothing moved. A ticket whose `expires_at` is one minute ahead can still be claimed.
  - Two claims of the same ticket started at the same time (two goroutines) → exactly one succeeds.
  - An error forced in step 7 leaves everything unchanged, `used_at` included.
- [x] 3.2 [backend] Add the domain errors and DTOs, the consumer-side `Repository` interface, and `Service.CreateGuestTransfer`/`ClaimGuestTransfer`:
  - 32 random bytes as base64url, stored as their sha256; the service does not compute the expiry, and returns the one the repository gives back;
  - `ErrHasAccount` when an account caller creates a ticket, `ErrAnonymousCaller` when an anonymous caller claims one, and `ErrInvalidTicket` for an empty ticket or one longer than 128 characters.

  Verify with `service_test.go` and a fake repository: the stored hash is the sha256 of the returned ticket, the returned `expiresAt` is exactly the one the fake repository returned, and each error case is covered.
- [x] 3.3 [backend] Implement both handlers, which only map types and errors (201, 204, 400, 403, 404). Change `Register` to take the repository, and wire `authrepo.NewPgRepository(db)` in `internal/platform/httpserver`. Verify with `handler_test.go` through the module router:
  - create → 201 with `ticket` and `expiresAt`, and no user id in the JSON; an account token → 403;
  - claim → 204, 404, 403 for an anonymous token, and 400 for a malformed body;
  - 401 without a token on both;
  - `GET /me` is unchanged.

  `make test` must pass.
- [x] 3.4 [backend] Update `backend/AGENTS.md`:
  - the `auth` module's operations and its repository;
  - why it writes report tables (design.md §4);
  - the «Neighbor without an account» paragraph, to say that signing in to an account moves the guest's data through a transfer ticket, while linking an email that keeps the same user id is HU-21.

  Verify that the text matches the contract.

## 4. Supabase configuration

- [x] 4.1 [all] In `supabase/config.toml`, add the callback URLs to `additional_redirect_urls` and the `[auth.external.google]` block with `env(...)` secrets (design.md §8). Create `supabase/.env.example` with sample values. Note the Google OAuth client setup (authorized redirect URI `http://127.0.0.1:54321/auth/v1/callback`) and the production dashboard settings in `README.md`, in Spanish. Verify that `supabase stop && supabase start` succeeds and that, with real values in `supabase/.env`, `GET http://127.0.0.1:54321/auth/v1/settings` lists `google: true`.

- [x] 4.2 [all] Add `supabase/templates/magic_link.html` and the `[auth.email.template.magic_link]` and `[auth.email.template.confirmation]` blocks to `supabase/config.toml` (design.md §9). Add the Brevo production steps of §9 to `README.md`, in Spanish. Verify after `make supabase-stop` and `make supabase-start`, using the local inbox:
  - a link requested for a new email and one for an existing account both arrive with the subject «Tu enlace para entrar a Punto Vecinal» and the Spanish body;
  - the button's link signs in through `/auth/callback`.

## 5. Frontend sign-in

- [x] 5.1 [frontend] Run `bun run generate:api` (after `make bundle`). Verify that `app/api/` exports `createGuestTransfer` and `claimGuestTransfer`, and that `bun run typecheck` passes.
- [x] 5.2 [frontend] Extend `stores/session.ts` as design.md §5 describes:
  - `isAccount`, `email` and `accountName`;
  - `requestEmailLink`, `signInWithGoogle`, `prepareGuestTransfer`, `claimPendingTransfer` (also called once from `initialize()` when an account session and a valid ticket exist), `saveAccountName` and `signOut`.

  Update `middleware/auth.global.ts` with the route rules of §5. Verify with `bun run typecheck`, then in the browser:
  - `/login` opens without a session and with a guest session;
  - with an account session, `/login` and `/welcome` redirect to `/`;
  - `/auth/callback` is reachable in every state.
- [x] 5.3 [frontend] Read the Figma frame `00b · Iniciar sesión` (mobile `5614:207594` and its PC counterpart). Build `pages/login.vue` and `pages/auth/callback.vue`, including the «¿Cómo quieres aparecer?» step, and point «Ya tengo una cuenta» in `welcome.vue` to `/login`. Verify in the browser against the local stack, using the local mail inbox for the links:
  - the screen matches 00b at 390 px and on desktop, with no navigation;
  - an invalid email is blocked with a message;
  - a valid email shows the «Te enviamos un enlace…» state;
  - opening the link signs in, asks the name once for a new email account, then enters Inicio;
  - a second sign-in does not ask for the name;
  - an expired or reused link shows «Este enlace ya no funciona» with «Pedir otro enlace», and a guest keeps their anonymous session (check that `GET /me` returns the same id);
  - with Google configured, a new Google account enters without being asked for a name, and cancelling returns to `/login` with a message;
  - the back button returns to welcome.
- [x] 5.4 [frontend] Verify the guest move end to end in the browser:
  - As a guest, publish a report, add an aporte on another neighbor's report and mark «También me afecta» on a third one. Then sign in with a new email from Perfil or the welcome screen.
  - Afterwards the published report shows «También me afecta» marked and not tappable, the third report stays marked with the same count, and the guest ticket is gone from `localStorage`.
  - Sign in to the same account in another browser and see the same states.
  - With the API stopped during the callback: the toast appears, the ticket stays, and the move happens on the next app load once the API is back.

## 6. Frontend account name, Perfil and sign out

- [x] 6.1 [frontend] Read the Figma frames `08b` (`5569:2207`) and `10b` (`5591:2244`) and their PC counterparts. Extend `ReportAuthorNameField.vue` with the account variant and the `context` prop, as design.md §6 describes, and pass `context` from `ReportStepReview.vue` and `ReportJoin.vue`. Verify in the browser:
  - with an account, step 3 shows the avatar, the name, «Se publica con los datos de tu cuenta.» and «Reportar como anónimo» off; publishing shows the account name on the report, and with the switch on it shows «Vecino anónimo»;
  - the join screen from the similar-reports dialog and from «Aportar» shows «Sumarme como anónimo», with the same two outcomes on the aporte;
  - as a guest, both screens behave exactly as before;
  - a draft started as a guest with a typed name, continued after signing in, publishes with the account name.

  `bun run typecheck` must pass.
- [x] 6.2 [frontend] Read the Figma frames `13 · Perfil` (`5514:1838`) and `13 · Perfil · con cuenta` (`5592:4294`). Replace `pages/profile.vue` with the header and action of design.md §7. Verify in the browser:
  - as a guest: «Vecino anónimo», «Sesión solo en este celular», and «Iniciar sesión» opening `/login`;
  - with an account: the name, «<correo> · cuenta guardada», and «Cerrar sesión» returning to the welcome screen;
  - after signing out, reopening the app shows the welcome screen, Reportar has no draft, and «Comenzar» creates a new guest whose `GET /me` id differs from the account's.

## 7. Integration

- [x] 7.1 [all] Run the whole flow at 390 px and on desktop against the local stack: guest entry, publish, sign in by email link, report moved, publish with the account name and as anonymous, join with the account name, sign out, then sign in again with Google if configured. Check every scenario of the change's specs that the earlier tasks did not cover, and run `openspec validate add-account-login --strict`.

## Workflow follow-up

- Archive the change with `/opsx:archive` once it is merged.
