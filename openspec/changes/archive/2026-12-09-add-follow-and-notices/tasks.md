# Tasks

Requires `add-report-comments` to be applied first (its migration and `report_comments`).

## 1. Contract

- [x] 1.1 [backend] Create `openapi/modules/notices.yaml` with the operations and schemas of design.md §7 (tag `notices`; `unsubscribeEmail` with `security: []`), reference every path and the `notices` tag from `openapi/openapi.yaml`, add `openapi/config/notices.yaml` (output `internal/notices/api/generated.go`, `include-tags: [notices]`), and add required `following` to `Report` in `reports.yaml`. Move `Location`/`ReportStatus` to `schemas/common.yaml` if both modules need them. Verify that `make bundle` succeeds and `openapi/dist/openapi.yaml` has the 11 operations with the `notices` tag.
- [x] 1.2 [backend] Run `make generate-api` from `backend/`. Verify that `internal/notices/api/generated.go` exists with the 11 methods in its `StrictServerInterface`, and that the `reports` `Report` type has `Following`.

- [x] 1.3 [backend] Update `openapi/modules/notices.yaml` for Figma `12 · Avisos · con cuenta` (design.md §7): `Notice` gains `distanceMeters` and `report.category`/`report.mine`. Run `make bundle` and `make generate-api`. Verify that `internal/notices/api/generated.go` has the new fields and still 11 operations in `StrictServerInterface`.

## 2. Database

- [x] 2.1 [db] Add the migration `add_follow_and_notices` (`make migration-new name=add_follow_and_notices`): `report_follows`, `report_events`, `notices` (with the partial unique index for grouping), `notification_settings`, `push_subscriptions`, `email_queue`, RLS enabled with no policies on all of them, the follow/event triggers of design.md §1, the `auth.users` trigger and backfill of design.md §2, and a comment on each trigger. Verify that `make db-reset` and `make db-lint` pass, and in `psql` that inserting a support row creates a follow and a `support` event, and that updating a report's status creates a `status` event.
- [x] 2.2 [backend] Add the `notices` entry to `backend/sqlc.yaml` and write `internal/notices/repository/queries/notices.sql`: follow/unfollow, report exists, list notices with cursor and unread count, mark read (own only), settings get/update, zone set/clear, push subscriptions add/remove/list by user/delete by endpoint, claim events (`skip locked`), the fan-out inserts/upserts per kind, email queue enqueue/claim groups/mark sent/mark failed, cleanup. Add `following` to `GetReport` in `reports.sql` and `MoveReportFollows` to the `auth` queries. Run `go tool sqlc generate`. Verify that all methods are generated and a second run leaves `git status` unchanged.

- [x] 2.3 [db] Amend the unreleased migration `add_follow_and_notices` with `distance_m` on `notices` (design.md §3). Verify that `make db-reset` and `make db-lint` pass.

## 3. Backend: platform clients and config

- [x] 3.1 [backend] Add `SMTP`, `WebPush`, `App.PublicURL`, `App.APIPublicURL` and `Email.UnsubscribeSecret` to `internal/platform/config` and `.env.example` (local Mailpit at `127.0.0.1:54325`; set `smtp_port = 54325` in `supabase/config.toml`). The API refuses to start with SMTP set and no unsubscribe secret. Verify with `config_test.go`.
- [x] 3.2 [backend] Implement `internal/platform/mailer` (SMTP, STARTTLS when offered, `Configured()`, HTML + text multipart, extra headers). Verify with a test against an in-process fake SMTP server: the message has both parts, the `List-Unsubscribe` headers and the subject in UTF-8.
- [x] 3.3 [backend] Add `github.com/SherClockHolmes/webpush-go` and implement `internal/platform/webpush` (`Configured()`, `PublicKey()`, `Send(sub, payload)` returning `ErrGone` on 404/410). Verify with a test against an `httptest` push endpoint: a 201 succeeds, a 410 returns `ErrGone`.

## 4. Backend: notices module API

- [x] 4.1 [backend] Create `internal/notices` with `domain.go`, `dto.go`, `repository/repository.go` (`PgRepository`), `service.go` (interfaces defined there) and `Register`, mounted in `httpserver/routes.go`. Verify with `go build ./...`.
- [x] 4.2 [backend] Implement follow/unfollow, list notices, mark read, settings get/update, zone set/clear and push subscription add/remove in the service, with 403 for guests and validation (zone ranges, endpoint is https and ≤ 2048, at least one field in the update). Verify with `service_test.go` (fake repository), including that a caller cannot mark another neighbor's notice read.
- [x] 4.3 [backend] Implement the unsubscribe token (sign and verify with `EMAIL_UNSUBSCRIBESECRET`) and `unsubscribeEmail`. Verify with tests: a valid token turns emails off for that user only, an altered or malformed token answers 400, and no response carries the user id or email.
- [x] 4.4 [backend] Implement the handlers (mapping only). Verify with `handler_test.go` through the module router: each operation's success code, 401 without a token (except `unsubscribeEmail`), 403 for a guest on `/me/*`, 404 for an unknown report on follow, 400 cases, and `GET /reports/{id}` in the `reports` tests returns `following`.

- [x] 4.5 [backend] Update the `notices.sql` queries, `domain.go`, `dto.go`, service and handler so `listNotices` returns the new fields (`report.category`, `report.mine` from the report's author, `distanceMeters`). Run `go tool sqlc generate`. Verify with service and handler tests: a notice of the caller's own report has `mine` true and another follower's has false; `distanceMeters` is null for kinds other than nearby.

## 5. Backend: worker and guest transfer

- [x] 5.1 [backend] Implement the fan-out of design.md §4 step 1 in `worker.go` and the repository. Verify with database tests (`TEST_DATABASE_URL=… make test`): an aporte notifies followers with accounts except the actor and not guests nor unfollowed neighbors; a status change notifies with the new status; three comments make one unread «3» notice and a comment after reading starts a new one; support notifies only the author, with the affected count; a report 200 m from a zone with nearby on creates a `nearby` notice and 500 m does not; two workers running together never process an event twice.
- [x] 5.2 [backend] Implement push delivery (step 2): payload, `tag`, skipping `support` and users with pushes off, deleting gone subscriptions. Verify with a service test using a fake pusher.
- [x] 5.3 [backend] Implement the email sweep (step 3) and `email.go` templates (Spanish, «Ver el reporte», «Dejar de recibir estos correos»). Verify with tests using a fake mailer and a controllable clock: three aportes within 3 minutes produce one email after 5 quiet minutes; a steady stream sends at 15 minutes; a failed send is retried with backoff and does not block other groups; emails off or without SMTP enqueue nothing.
- [x] 5.4 [backend] Start `notices.RunWorker` from `main.go` with the server context, logging once when SMTP or push are not configured. Call `MoveReportFollows` inside the claim transaction in `internal/auth/repository`. Verify with the auth database test that a claim moves follows without duplicates, and that `make run` starts with and without SMTP/push settings.
- [x] 5.5 [backend] Update `backend/AGENTS.md` (the `notices` module and its operations, the triggers, `notification_settings` kept from `auth.users`, the worker, the new settings, `GetReport` reading `report_follows`) and `README.md` (in Spanish: production SMTP, VAPID key generation, the unsubscribe secret). Verify that `make test` and `make vet` pass.

- [x] 5.6 [backend] Make the nearby fan-out fill `distance_m` (design.md §3 and §4). Verify with a database test: a report 200 m from the zone gives `distance_m` close to 200 and it does not change when the zone moves.

## 6. Frontend

- [x] 6.1 [frontend] Run `bun run generate:api` (after `make bundle`). Verify that `app/api/` exports the 11 `notices` operations, `Report` has `following`, and `bun run typecheck` passes.
- [x] 6.2 [frontend] Add «Seguir» / «Dejar de seguir» to the report page for accounts, and mark the notice read when the URL has `?notice=` (design.md §9). Verify in the browser: the button reflects the state, toggling shows the right toast and survives a reload, a guest does not see it, and a failure keeps the state with a Spanish message.
- [x] 6.3 [frontend] Run `bun run generate:api` again (after `make bundle`), then build the account view of `pages/notices.vue` from Figma `12 · Avisos · con cuenta` (`5592:4230`) and its PC frame `5592:208594`, and the «Mi zona» auto-set on mount (design.md §9). Verify in the browser: notices newest first under «Hoy» / «Esta semana» / «Antes», the title and detail line of each kind (nearby category and distance, comments as «N comentarios nuevos» with the report title, «Tu reporte…» only for the author), the unread dot, tap opens the report and the dot is gone on return, empty and error states, «Ver más»/infinite load, no «Marcar leídos» button, and with location already granted and no zone, opening Avisos saves it (with it not granted, no prompt appears).
- [x] 6.4 [frontend] Replace the guest message in `pages/notices.vue` (design.md §9, «Avisos for guests»). Verify in the browser as a guest: the text no longer mentions «próximamente», «Guardar mi cuenta» opens Perfil scrolled to «Guarda tu cuenta», and «Ya tengo cuenta» opens the sign-in screen.
- [x] 6.5 [frontend] Re-read Figma `13 · Perfil · con cuenta` (`5592:4294`) and its PC frame and add «Ajustes» to `pages/profile.vue`: the three switches and «Mi zona» (design.md §9). Verify in the browser at 390 px and on desktop: defaults for a new account, each switch persists after reload, a failed save reverts with a message, «Mi zona» can be set on the map, from the current location and removed, denied location shows the message, and guests do not see «Ajustes».
- [x] 6.6 [frontend] Add `public/sw.js`, `plugins/push.client.ts`, `composables/useWebPush.ts` and `components/WebPushPrompt.vue`, open the prompt after the first follow (publish, join, aporte, support) and wire the Perfil switch to `subscribe`/`unsubscribe`. Verify in Chrome on localhost: the dialog appears once for a new account, «Ahora no» never shows it again (also after a reload), «Activar» + allow turns the switch on, an aporte from another account shows a notification that opens the report and marks it read, three comments show one replaced notification, turning the switch off stops them, a blocked permission shows the message, and without `WEBPUSH_*` neither the dialog nor the switch appears.
- [x] 6.7 [frontend] Add the public `/unsubscribe` page and let it through `middleware/auth.global.ts` without a session. Verify in a private window: a link from a Mailpit email shows the confirmation and Perfil then shows «Avisos por correo» off; a tampered token shows «Este enlace no funciona.».

## 7. Integration

- [x] 7.1 [all] With the local stack, Mailpit and VAPID keys: account A publishes a report; account B joins it (gets the push prompt, accepts); A adds two aportes and changes nothing else; B comments. Verify: B gets two aporte notices, one email in Mailpit with both aportes after ~5 minutes and two push notifications; A gets one grouped comment notice and a support notice; nobody is notified of their own action; unsubscribing from B's email works. Run `openspec validate add-follow-and-notices --strict`.

## Workflow follow-up

- Archive `add-report-comments` before this change, then archive this one with `/opsx:archive`.
