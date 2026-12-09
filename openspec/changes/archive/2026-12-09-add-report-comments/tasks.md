# Tasks

## 1. Contract

- [x] 1.1 [backend] In `openapi/modules/reports.yaml`, add `createReportComment` (`POST /reports/{id}/comments`) and `listReportThread` (`GET /reports/{id}/thread`), tag `reports`, with the schemas `NewComment`, `Comment`, `ThreadItem` and `ThreadPage`, and add the required `commentCount` to `Report` (design.md §1). Reference both paths from `openapi/openapi.yaml`. Verify that `make bundle` from `backend/` succeeds and `openapi/dist/openapi.yaml` has both operations with the `reports` tag.
- [x] 1.2 [backend] Run `make generate-api` from `backend/`. Verify that the `reports` `StrictServerInterface` has `CreateReportComment` and `ListReportThread`, and that `go build ./...` fails only because `Handler` does not implement them yet.

## 2. Database

- [x] 2.1 [db] Add the migration `add_report_comments` with `report_comments`, its two indexes and RLS enabled (design.md §2) via `make migration-new name=add_report_comments`. Verify that `make db-reset` and `make db-lint` pass.
- [x] 2.2 [backend] Add `InsertComment`, `CountRecentComments` and `ListThread` to `internal/reports/repository/queries/reports.sql`, `comment_count` to `GetReport`, and `MoveReportComments` to the `auth` queries (design.md §3, §4). Run `go tool sqlc generate`. Verify that the methods are generated and a second run leaves `git status` unchanged.

## 3. Backend: comments and thread

- [x] 3.1 [backend] Add `Comment` and `ThreadItem` to `domain.go`, the DTOs to `dto.go` (`ReportDTO.CommentCount` too), the repository methods to `PgRepository` and the `Repository` interface in `service.go`. Verify with `go build ./...`.
- [x] 3.2 [backend] Implement `Service.AddComment` and `Service.ListThread` (design.md §3). Verify with `service_test.go` (fake repository): text trimmed and checked 1–500, name trimmed and checked ≤40 with blank meaning none, unknown report → not found, 20 comments in 10 minutes → rate limited with the seconds to wait, no support is marked, the thread asks for `limit + 1` and sets `nextCursor` only when there are more, a malformed cursor is rejected, and aporte photos get a signed link while comments get none.
- [x] 3.3 [backend] Implement the `CreateReportComment` and `ListReportThread` handlers and map `commentCount` in `GetReport`. Verify with `handler_test.go` through the module router: 201 with the comment; 400 for empty, too long text or too long name; 404 for an unknown report; 429 with `Retry-After`; 401 without a token; the thread mixes kinds oldest first and pages without repeats; `GET /reports/{id}` returns `commentCount`; no body carries a user id.
- [x] 3.4 [backend] Call `MoveReportComments` inside the claim transaction in `internal/auth/repository`. Verify with the database test (`TEST_DATABASE_URL=... make test`): after a claim the account is the author of the guest's comment, and a failure partway moves no comment.
- [x] 3.5 [backend] Update `backend/AGENTS.md`: list `POST /reports/{id}/comments` and `GET /reports/{id}/thread` under `reports`, and add comments to what the guest transfer moves. Verify that `make test` and `make vet` pass.

## 4. Frontend

- [x] 4.1 [frontend] Run `bun run generate:api` (after `make bundle`). Verify that `app/api/` exports `createReportComment` and `listReportThread`, `Report` has `commentCount`, and `bun run typecheck` passes.
- [x] 4.2 [frontend] Ask the user for the Figma frame link of the report page with «Escribe un comentario» (mobile and PC) and read it. Replace `ReportContributions.vue` with `ReportThread.vue` on `listReportThread` (design.md §5). Verify in the browser that «Aportes y comentarios · N» counts both, aportes show «Aporte» and their photo, comments show neither, the order is oldest first, «Ver más» loads more past 20, the empty and error states show, and author names are not links.
- [x] 4.3 [frontend] Add the `comment` context to `ReportAuthorNameField.vue` and build `ReportCommentForm.vue` under the thread (design.md §5). Verify in the browser at 390 px and on desktop:
  - a guest sends a comment that appears as «Vecino anónimo»; with «Mostrar mi nombre o apodo» on it shows the saved or typed name; on with a blank name nothing is sent and a Spanish message asks for it;
  - an account comments with its name, and as «Vecino anónimo» with «Comentar como anónimo» on;
  - after sending, the field empties, the comment shows last and the count goes up by one; the affected count does not change;
  - a blank text cannot be sent, 500 is the maximum, and a failure or a 429 keeps the text with the right Spanish message.

## 5. Integration

- [x] 5.1 [all] With the local stack running, as a guest comment on a report, then sign in with email from the same device. Verify the comment keeps its author name, still shows on the report, and no private-message option exists anywhere in the app. Run `openspec validate add-report-comments --strict`.

## Workflow follow-up

- Archive the change with `/opsx:archive` after review.
