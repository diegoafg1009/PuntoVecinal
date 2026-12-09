# Punto Vecinal backend

Also read the root `AGENTS.md`: its rules (spec first, git, secrets, language) apply here.

## Applying OpenSpec changes from here

When you run `/opsx:apply` (or the `openspec-apply-change` skill) from `backend/`, do only the tasks prefixed `[backend]`. That includes the contract tasks (editing `openapi/` and running `make generate-api`). Leave `[frontend]` and `[all]` tasks unchecked and, when you finish, list the tasks that remain for other folders. `[db]` tasks (Supabase migrations) are also done from here, since sqlc depends on them. If a task has no prefix, ask which area it belongs to.

## Stack

- **Language:** Go. The API is our own: Supabase does not replace the backend.
- **Database:** Supabase Postgres with PostGIS (locations and distances) and pgvector (text similarity).
- **Authentication:** Supabase Auth. The API verifies the Supabase JWT on every request; RLS in the database is a second barrier, not the only one.
- **Neighbor without an account:** uses an anonymous Supabase session. When they sign in to an account, which has its own user id, what they did as a guest on that device (reports, aportes, comments and support) moves to it through a one-time transfer ticket (see the `auth` module under [Code layout](#code-layout)). A guest can also save the account without moving anything: the frontend asks Supabase to link an email to the anonymous session (`updateUser({ email })`), and once the emailed link is confirmed the same user id becomes an account (HU-21).
- **Files:** any S3-compatible object storage, chosen only by the `S3_*` settings: RustFS locally (`make storage-start`), any S3 provider in production. The bucket is private; photos are served through signed links that expire after one hour.
- **Embeddings:** Voyage AI (`voyage-4`, 1024 dimensions), stored with pgvector. Only the report title and details are sent (see `reports.comparableText`), never the author name, the reference, the location, photos or any user data. `VOYAGE_APIKEY` enables similar reports and the background job that embeds reports published while Voyage was unreachable (every 5 minutes, up to 20 reports per round). Without a key the similar-reports check answers 503 and publishing works as before.

## Code layout

The API is split into modules. Each module owns a slice of the contract and its own code:

```
openapi/                    at the repository root: shared by backend and frontend
  openapi.yaml              root contract: info, global security, tags, /healthz, $refs to module paths
  modules/<module>.yaml     paths (and module-only schemas) of one module
  schemas/common.yaml       responses and schemas shared by several modules
  config/<module>.yaml      oapi-codegen config of one module
  dist/openapi.yaml         bundle built by Redocly (generated, ignored by git)
backend/
  internal/
    <module>/
      api/generated.go      generated HTTP layer of the module (never edited)
      handler.go            implements the generated StrictServerInterface; only adapts types
      service.go            business logic of the module
    platform/               shared infrastructure
      auth/                 token verification (Verifier, Claims) and the contract-driven auth middleware
      httpserver/           router, CORS, request logging; mounts every module
      httperror/            shared 500 handler for errors returned by handlers
      embedding/            Voyage AI client (`Voyage.Embed`); `ErrUnavailable` for no key, transport errors and non-2xx answers
      imaging/              photo cleaning: decode JPEG/PNG and re-encode as JPEG, which drops EXIF/GPS
      storage/              S3-compatible client (`S3`: `Put`, `Delete`, signed `URL`), AWS SDK for Go v2
      config/, database/, logging/
```

Today the modules are `auth`, `categories` (`GET /categories`), `notices`, `reports` and `system` (`GET /healthz`). `auth` has:

- `GET /me`: the caller's user id and whether the session is anonymous;
- `POST /me/guest-transfers`: a single-use ticket, valid for one hour, tied to the caller's anonymous session (403 for a caller with an account). Only its sha256 is stored, in `guest_transfers`; the database sets and checks the expiry, and a new ticket replaces the caller's earlier unused ones;
- `POST /me/guest-transfers/claim`: moves the ticket's anonymous user's reports, aportes, comments and support to the caller's account (204; 400 for a malformed body or an empty or too long ticket, 403 for an anonymous caller, 404 for an unknown, used or expired ticket).

Its repository (`internal/auth/repository`) writes `reports`, `report_contributions`, `report_comments` and `report_supports`, tables of the `reports` module, on purpose: consuming the ticket and moving the data must be one transaction, so that a failure moves nothing and leaves the ticket claimable, and modules do not share transactions. That SQL belongs to `auth` and is covered by its tests. The move also keeps every neighbor counted once: duplicate support is dropped, and an author never keeps a support row on their own report (that cleanup runs after the reports change author, so it also catches support added while the move runs).

`reports` has:

- `POST /reports` (publish, multipart), `GET /reports` (feed, with the optional `category` and `status` filters), `GET /reports/map` (same filters), `GET /reports/search` and `GET /reports/{id}`, which also returns the affected count, the number of aportes, the number of comments and the caller's support state;
- `POST /reports/similar`: open reports within 300 m whose title and details are close in meaning (503 when Voyage is unavailable);
- `GET /me/reports`: the caller's own reports, newest first, paginated with a cursor, each with its id, title, status and date, plus the total; it works for a guest and for an account;
- `PUT`/`DELETE /reports/{id}/support`: "También me afecta" (409 for the author, who always counts as affected);
- `GET`/`POST /reports/{id}/contributions`: list the aportes of a report, and add one (text, optional photo, optional author name), which also marks the caller's support in one transaction;
- `POST /reports/{id}/comments`: add a public comment (JSON: text of 1 to 500 characters, optional author name of up to 40). It never marks support. At most 20 comments per neighbor in any 10 minutes (429 with `Retry-After`); comments live in `report_comments`;
- `GET /reports/{id}/thread`: the aportes and the comments of a report together, oldest first, paginated with a cursor over `(created_at, id)`; each item says whether it is an `aporte` or a `comment`, and only aportes carry a photo link.

`notices` has:

- `PUT`/`DELETE /reports/{id}/follow`: follow or unfollow (guests too; 404 for an unknown report). `GET /reports/{id}` returns `following`, read by `GetReport` from `report_follows` (a subquery on another module's table, like `auth` writing reports' tables);
- `GET /me/notices` (cursor over `(updated_at, id)`, with `unreadCount`) and `POST /me/notices/{id}/read` (own notices only, 404 otherwise);
- `GET`/`PATCH /me/notification-settings` (the three switches, `webPushAsked`, `hasEmail`, `zone`, and `webPushKey`, the public VAPID key or null), `PUT`/`DELETE /me/zone` ("Mi zona"), `PUT`/`DELETE /me/push-subscriptions`. All `/me/*` answer 403 to a guest;
- `POST /email/unsubscribe?token=` (public, `security: []`): the token is `base64url(user id ‖ HMAC-SHA256(EMAIL_UNSUBSCRIBESECRET, "unsubscribe:" ‖ user id))`; it also serves RFC 8058 one-click.

How news becomes notices: database triggers (commented in the migration `add_follow_and_notices`) follow reports and record rows in `report_events` in the same transaction as the change: report insert (author follows, `published`), status update (`status`), support insert (supporter follows, `support`), aporte insert (author follows, `aporte`), comment insert (`comment`, no follow). The guest transfer uses `UPDATE`, so it fires none. `notification_settings` (one row per account, with its confirmed email) is kept by a trigger on `auth.users`, so sqlc never reads that schema. `notices.RunWorker` (started from `main.go`) every 10 s claims events with `for update skip locked` (safe with several instances), creates notices (comments and support are grouped in one unread notice per report), pushes them (not support) and every 60 s emails aporte and status news grouped per neighbor and report (after 5 quiet minutes or 15 minutes of waiting; retries at 1, 5 and 30 minutes; dropped after 5 attempts). Without `SMTP_HOST` nothing is queued; without `WEBPUSH_*` nothing is pushed. Settings: `SMTP_*`, `WEBPUSH_PUBLICKEY`/`PRIVATEKEY`/`SUBJECT`, `APP_PUBLICURL`, `API_PUBLICURL`, `EMAIL_UNSUBSCRIBESECRET` (required with SMTP). Local emails: Mailpit on `127.0.0.1:54325` (web view at `:54324`).

Each module exposes a `Register(r chi.Router, verifier auth.RequestVerifier, ...)` function (modules that need the database or file storage also take their repository or store), which `internal/platform/httpserver` calls to mount it.

## Contract

The OpenAPI contract lives in `openapi/` at the repository root (the frontend generates its client from it too) and is the source of truth for the API. Update it first, then the code. If code and contract disagree, the contract wins; flag the mismatch.

### How the contract is organized

- **Root file** (`openapi/openapi.yaml`): `info`, global `security`, the `tags` list, the `bearerAuth` security scheme, and the paths that are not in a module (`/healthz`). Module paths are referenced, not copied: `$ref: ./modules/auth.yaml#/paths/~1me`.
- **Module files** (`openapi/modules/<module>.yaml`): a `paths:` map with the module's operations, plus a `components:` section for schemas only that module uses (for example `Me` in `auth.yaml`, referenced locally as `#/components/schemas/Me`).
- **Shared schemas** (`openapi/schemas/common.yaml`): top-level keys that are responses or schemas used by more than one module (for example `Unauthorized`). Reference them from a module with `$ref: ../schemas/common.yaml#/Unauthorized`. A schema used by a single module stays in that module's file; move it to `common.yaml` only when a second module needs it.
- **Conventions for every operation:**
  - `operationId` in camelCase (`getMe`); it becomes the Go method name (`GetMe`).
  - Exactly one tag, equal to the module name in lowercase (`auth`, `categories`, `system`). The tag is what assigns the operation to a module's generated code, so a missing or wrong tag drops the operation from every module.
  - `security` is inherited from the root (bearer token required). Write `security: []` only to make an operation public (today only `/healthz`).
- **Bundle:** [Redocly CLI](https://redocly.com/docs/cli) resolves every `$ref` and writes `openapi/dist/openapi.yaml` (`make bundle`). `dist/` is generated and ignored by git; never edit or commit it. The bundle is the only input of code generation.

### How authentication follows the contract

`internal/platform/auth` provides a middleware (built with `OapiRequestValidatorWithOptions`) that applies the contract's `security`: operations with `security: []` pass without a token, every other operation needs a valid Supabase bearer token, and the verified `Claims` (user id and anonymous flag) are put in the request context (`auth.ClaimsFrom`). A module's `Register` builds this middleware from its own embedded contract, so a new operation is protected by default. Handlers never check tokens themselves. The middleware does not validate request bodies and hides the body from the validator (which would read it whole into memory), so a handler that takes a body, such as the multipart upload of `POST /reports`, reads it with its own size limits and the service validates every field.

## Code generation

### HTTP layer

The HTTP layer (routes, handler interfaces, request and response types) is always generated from the contract with [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen). Never write it by hand and never edit generated files (`internal/<module>/api/generated.go`).

- Config: one file per module in `openapi/config/`. All of them generate models, a chi router, a strict server and the embedded spec, into package `api`, and use `output-options.include-tags: [<module>]` so each run only generates that module's operations (unused schemas are pruned).
- Output: `internal/<module>/api/generated.go`. These files are committed together with the contract change that produced them. The embedded contract inside each file also lists the other modules' paths, but empty (no operations); this is harmless.
- Command, from `backend/`:

  ```
  make generate-api
  ```

  It runs `make bundle` (Redocly, needs Node; the version is pinned in the `Makefile` and run through `npx`) and then oapi-codegen once per file in `openapi/config/`. oapi-codegen is pinned as a Go tool in `go.mod` (`go get -tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest`), so everyone uses the same version. Running it twice must leave `git status` unchanged.

### Changing an endpoint

1. Edit the module's file in `openapi/modules/` (and `schemas/common.yaml` if a schema is shared).
2. `make generate-api`.
3. Adjust the module's `handler.go` to the regenerated `StrictServerInterface`; put the logic in `service.go`. Handlers only adapt generated types to the service.
4. Add or update the tests of the module.

### Adding a module

1. Create `openapi/modules/<module>.yaml` with the paths, and reference each path from `openapi/openapi.yaml` (plus a tag with the module name in its `tags` list).
2. Create `openapi/config/<module>.yaml`, copying an existing config and changing `output` (`internal/<module>/api/generated.go`) and `include-tags`.
3. `make generate-api`.
4. Create `internal/<module>/` with `handler.go`, `service.go`, `domain.go` (models), `dto.go` and `Register(r chi.Router, verifier auth.RequestVerifier, ...) error` (copy `internal/auth/` as a reference), and mount it in `internal/platform/httpserver/routes.go`.
5. Add tests: handlers through the module's router with a fake verifier, including a 401 without a token for protected operations.

### Database access

Database access code is always generated with [sqlc](https://sqlc.dev) from the Supabase migrations (the schema) and hand-written SQL queries. Never hand-write row structs or query functions, and never edit generated files.

- Config: `backend/sqlc.yaml` (PostgreSQL, pgx/v5), with one entry per module that touches the database. A new module adds its own entry.
- Schema: `supabase/migrations/` at the repo root. sqlc reads the migrations directly, so there is no separate schema file to keep in sync.
- Layout: each module owns its database access, inside `internal/<module>/repository/`:

  ```
  internal/<module>/
    repository/
      queries/<module>.sql   hand-written SQL, each query annotated with `-- name: QueryName :one|:many|:exec`
      sqlc/                  generated (db.go, models.go, querier.go, <module>.sql.go), package `sqlc`, never edited
      repository.go          manual: `PgRepository` (wraps `sqlc.Queries`, returns the module's own types)
    domain.go                domain models (entities, value types, errors)
    dto.go                   DTOs: what the service takes and returns
    service.go
  ```
  The service defines the `Repository` interface it needs (in `service.go`, next to its consumer) and `PgRepository` implements it, so the service never depends on the generated code. Domain models live in `domain.go`, never in `service.go`. Services take DTOs (`dto.go`) as parameters and return DTOs, never domain entities; the handler maps DTOs to the generated API types, and the service maps between DTOs and entities. and the repository returns them directly (no duplicate row types). Interfaces are always defined where they are consumed, never next to their implementation. `internal/platform/database/` only holds the connection pool.
- Command, from `backend/`:

  ```
  go tool sqlc generate
  ```

  sqlc is pinned as a Go tool in `go.mod` (`go get -tool github.com/sqlc-dev/sqlc/cmd/sqlc@latest`).
- Flow for any schema change: add a new Supabase migration → write or adjust the queries → run the command → use the generated methods from the domain logic.
- Types sqlc cannot map on its own (for example PostGIS `geography` or pgvector `vector`) are mapped with `overrides` in `sqlc.yaml`, not by editing generated code.

## Conventions

- Generated files (`internal/<module>/api/generated.go`, sqlc output) are never edited by hand; change the contract or the SQL and regenerate.
- Schema changes go in versioned Supabase migrations; never edit a migration that has already been applied.
- Every user-dependent query filters by the user's id in addition to the RLS policies.
- Photos are processed on the server before storing them (for example, stripping EXIF metadata that carries the phone's location).

## Commands

Run everything from `backend/`. The `Makefile` wraps the commands; `make help` lists them all.

Setup:

1. `cp .env.example .env` and fill in the values. The API reads real environment variables first and `.env` as a fallback (viper, see `internal/platform/config`).
2. `make supabase-start` brings up the local Supabase stack (needs Docker). `make supabase-status` prints its URLs.
3. `make storage-start` brings up RustFS, the local S3-compatible storage (`compose.yaml`, needs Docker), and creates the bucket `punto-vecinal`. `.env.example` already points the `S3_*` settings at it; the API does not start without `S3_ENDPOINT`, `S3_BUCKET`, `S3_ACCESSKEY` and `S3_SECRETKEY`.

Daily use:

| Command | What it does |
| --- | --- |
| `make run` | Run the API (`go run ./cmd/punto-vecinal-api`). |
| `make watch` | Run with live reload (air, config in `.air.toml`). |
| `make build` | Build the binary (`./main`). |
| `make test` | Run all tests (`go test ./... -v`). Tests that need a database are skipped unless `TEST_DATABASE_URL` points at a migrated one. |
| `make fmt` / `make vet` / `make tidy` | Format, vet, and tidy modules. |

The database tests (today `internal/auth/repository`) create their own rows and remove them. With the local stack up and migrated:

```
TEST_DATABASE_URL=postgresql://postgres:postgres@127.0.0.1:54322/postgres make test
```

Code generation (see [Code generation](#code-generation)):

| Command | What it does |
| --- | --- |
| `make bundle` | Bundle `../openapi/` into `../openapi/dist/openapi.yaml` with Redocly CLI. |
| `make generate-api` | Bundle the contract and regenerate the HTTP layer of every module. |
| `make generate-db` | Regenerate database access from the migrations and queries. |
| `make generate` | Both of the above. |

Database:

| Command | What it does |
| --- | --- |
| `make migration-new name=<name>` | Create a new Supabase migration. |
| `make db-reset` | Recreate the local DB from all migrations. |
| `make db-lint` | Lint the local DB schema. |
| `make supabase-stop` | Stop the local stack. |

Object storage:

| Command | What it does |
| --- | --- |
| `make storage-start` | Start RustFS and create the bucket (console at `http://127.0.0.1:9001/rustfs/console/`, user and password `rustfsadmin`). |
| `make storage-stop` | Stop RustFS; the stored files are kept in the `rustfs-data` volume. |

`S3_PUBLICENDPOINT` is the host put in signed links, for when browsers reach the storage by another address than the API (it defaults to `S3_ENDPOINT`). `S3_FORCEPATHSTYLE=true` is needed for RustFS; most providers use `false`. Production examples are commented in `.env.example`.

Check the API is up with `curl -i localhost:8080/healthz` (200 when it can reach the database).
