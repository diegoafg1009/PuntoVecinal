# Design

## Context

See proposal.md for why. The current state that shapes the approach:

- **Aportes** live in `report_contributions` (`supabase/migrations/20261112225245_add_similarity_and_participation.sql`): `author_id` (never shown), `author_name` (null = «Vecino anónimo»), `text`, `photo_key`, `created_at`, with the indexes `(report_id, created_at, id)` for listing and `(author_id, created_at desc)` for the rate limit.
- **Listing aportes** (`ListContributions` in `internal/reports/repository/queries/reports.sql`) pages oldest first with a `(created_at, id)` keyset and an opaque cursor; `GetReport` counts aportes in a subquery (`contribution_count`).
- **Rate limit of aportes** (`CountRecentContributions`): count and oldest row in the window, so the service computes the seconds to wait for the 429.
- **Guest transfer** (`internal/auth/repository/queries/*.sql`): one transaction moves `reports`, `report_contributions` and `report_supports` from the anonymous user to the account (`MoveReportContributions` updates `author_id`).
- **Report page** (`frontend/app/pages/reports/[id]/index.vue`) ends with `ReportContributions.vue`: an infinite query on `listReportContributions` under the heading «Aportes y comentarios · {contributionCount}».
- **Author name** (`components/ReportAuthorNameField.vue`) has the contexts `report` and `join`: for a guest the switch «Mostrar mi nombre o apodo» (filled with `session.savedName` when turned on), for an account the account name and a switch to stay anonymous.
- **Figma**: the report frames show «Escribe un comentario» under the list; the participation change left it out. The exact layout of the input row is checked against the frame during apply (ask the user for the frame link, the Figma account has a daily call limit).

## Goals / Non-Goals

**Goals:**
- Comments as their own table: they never mark support and later stories (notices, moderation) treat them differently from aportes.
- One thread on the page, paged correctly across both kinds.
- No change to existing operations' behavior.

**Non-Goals:**
- Removing `listReportContributions`; it keeps working for any client that uses it.
- Notices about comments (decided in the follow-and-notices change).

## Decisions

### 1. Contract (`openapi/modules/reports.yaml`, tag `reports`)

**`createReportComment` — `POST /reports/{id}/comments`**, JSON body `NewComment` `{ text (string, 1–500 after trim), authorName (string, ≤40, optional) }`.
- `201` → `Comment` `{ id (uuid), text, authorName (string, nullable), createdAt (date-time) }`.
- `400` (text) for invalid fields, common `401`, `404` for an unknown report, `429` with the same `RateLimited` body and `Retry-After` header that `createReportContribution` uses.

**`listReportThread` — `GET /reports/{id}/thread`**, query `cursor` and `limit` (1–50, default 20) described as in `listReportContributions`.
- `200` → `ThreadPage` `{ items: ThreadItem[], nextCursor (string, nullable) }`.
- `ThreadItem` `{ kind ("aporte" | "comment"), id (uuid), text, authorName (nullable), createdAt, photoUrl (string, nullable; only aportes) }`.
- `400` for a bad cursor or limit, `401`, `404`.

**`Report`** gains `commentCount` (integer ≥ 0, required).

The root `openapi/openapi.yaml` references both new paths. All schemas stay in `reports.yaml`.

**Why JSON and not multipart:** a comment has no photo.
**Why a new thread operation instead of changing `listReportContributions`:** adding comments to that list would change what an existing operation returns and break its spec («lists a report's aportes»). A separate read keeps both meanings clear.
**Why not two lists merged on the client:** two independent cursors cannot give one correct oldest-first order across pages without fetching ahead on both sides.

### 2. Database

Migration `add_report_comments`:

```sql
create table public.report_comments (
  id uuid primary key default gen_random_uuid(),
  report_id uuid not null references public.reports (id) on delete cascade,
  author_id uuid not null references auth.users (id),   -- never shown
  author_name text check (length(author_name) between 1 and 40),
  text text not null check (length(text) between 1 and 500),
  created_at timestamptz not null default now()
);
create index report_comments_report_idx on public.report_comments (report_id, created_at, id);
create index report_comments_author_idx on public.report_comments (author_id, created_at desc);
alter table public.report_comments enable row level security;
```

RLS enabled with no policies, like the other report tables: only the API's role touches it.

### 3. Backend (`internal/reports`)

- **Queries** (`repository/queries/reports.sql`):
  - `InsertComment :exec`, `CountRecentComments :one` (count and oldest since `@since`, like `CountRecentContributions`).
  - `ListThread :many`: `UNION ALL` of aportes (`'aporte' AS kind, photo_key`) and comments (`'comment', NULL`) for the report, filtered by the `(created_at, id) > cursor` keyset on each side, `ORDER BY created_at, id LIMIT @row_limit`. Ids are UUIDs from both tables, so `(created_at, id)` stays a total order. Never selects `author_id`.
  - `GetReport` gains `comment_count` as a subquery, like `contribution_count`.
- **Domain / DTOs:** `Comment` and `ThreadItem` in `domain.go`; `NewCommentDTO`, `CommentDTO`, `ThreadQueryDTO`, `ThreadPageDTO` in `dto.go`; `ReportDTO` gains `CommentCount`.
- **Service:** `AddComment` trims and validates text and name, checks the report exists (`GetAuthor` → 404), applies the limit (20 in 10 minutes → `ErrRateLimited` with seconds to wait), and inserts. It does not touch support. `ListThread` reuses the cursor encoding and limit validation of `ListContributions`, asks for `limit + 1`, and signs the photo link of each aporte as the aporte list does.
- **Handler:** decodes the JSON body (with the same body size guard style the module uses), maps DTOs to the generated types; error mapping as in aportes.

### 4. Guest transfer (`internal/auth/repository`)

Add `MoveReportComments :exec` (`update report_comments set author_id = @target where author_id = @source`) and call it inside the existing claim transaction, next to `MoveReportContributions`. Comments carry no support, so no dedup is needed.

### 5. Frontend

- **`ReportContributions.vue` → `ReportThread.vue`:** infinite query on `listReportThread`; heading «Aportes y comentarios · {contributionCount + commentCount}»; each item shows avatar, author («Vecino anónimo» when null) · relative date, text; aportes add a small «Aporte» badge and their photo. Empty state: «Todavía no hay aportes ni comentarios.». Authors are plain text.
- **Comment input** (`ReportCommentForm.vue`, under the thread): `UForm` with `UTextarea` (autoresize, `maxlength` 500, counter when close to the limit), a send button disabled while the trimmed text is empty or a request is running, and `ReportAuthorNameField` with a new `comment` context (guest: «Mostrar mi nombre o apodo»; account: «Comentar como anónimo», helper «Comentas con los datos de tu cuenta.»). Submits through the generated `createReportComment` mutation.
- **After sending:** clear the text, invalidate the thread query and the report query (count), so the new comment shows at the end once loaded. Errors: 429 → «Escribiste muchos comentarios seguidos. Espera unos minutos.»; other → «No pudimos enviar tu comentario. Inténtalo de nuevo.»; the text is kept in both cases.

## Risks / Trade-offs

- [The union query scans two tables per page] → Both sides use their `(report_id, created_at, id)` index and the limit; threads are small (tens of items).
- [Spam in comments before moderation exists] → Rate limit per neighbor; comments are public text only (no links rendered as HTML, no photos). Moderation comes with the moderator panel.
- [Thread re-fetch after sending may not show the new comment when there are more pages not loaded yet] → The new comment is last, so it is only visible once all pages load; acceptable for small threads. If needed, append the returned comment to the last loaded page instead of refetching.

## Migration Plan

Deploy the migration, then the API, then the frontend. Rollback: deploy the previous frontend and API; the `report_comments` table can stay (unused) or be dropped by a new migration.
