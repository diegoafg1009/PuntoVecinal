# Tasks

## 1. Contract

- [x] 1.1 [backend] In `openapi/modules/reports.yaml`, add `listMyReports` (`GET /me/reports`, tag `reports`) with `cursor` and `limit`, and the schemas `MyReport` and `MyReportPage`, as design.md §1 describes. Reference the path from `openapi/openapi.yaml`. Verify that `make bundle` from `backend/` succeeds and that `openapi/dist/openapi.yaml` has the operation with the `reports` tag.
- [x] 1.2 [backend] Run `make generate-api` from `backend/`. Verify that the `reports` `StrictServerInterface` has `ListMyReports`, and that `go build ./...` fails only because `Handler` does not implement it yet.

## 2. Backend

- [x] 2.1 [backend] Add the `ListMyReports` and `CountMyReports` queries to `internal/reports/repository/queries/reports.sql` (design.md §2; the existing `reports_author_id_created_at_idx` index serves them, so there is no migration). Run `go tool sqlc generate`. Verify that both are generated and that a second run leaves `git status` unchanged.
- [x] 2.2 [backend] Add the `MyReport` model to `domain.go`, the DTOs to `dto.go`, the two methods to `PgRepository` and to the `Repository` interface in `service.go`, and `Service.ListMyReports`, which reuses the feed's cursor and limit handling. Verify with `service_test.go` (fake repository): only the caller's id is queried, `nextCursor` is set when there are `limit + 1` rows and null otherwise, a malformed cursor is rejected, and `total` comes from the count.
- [x] 2.3 [backend] Implement the `ListMyReports` handler, which only maps types and errors. Verify with `handler_test.go` through the module router: 200 with items, total and `nextCursor`; 200 with an empty list and total 0; 400 for a malformed cursor or a limit out of range; 401 without a token; and no user id in the body.
- [x] 2.4 [backend] Update `backend/AGENTS.md`: list `GET /me/reports` under `reports`, and replace the sentence saying HU-21 is not built with one line on how a guest saves the account (Supabase email link, same user id, nothing moves). Verify that `make test` passes.

## 3. Supabase configuration

- [x] 3.1 [all] Add `supabase/templates/save_account.html` and the `[auth.email.template.email_change]` block with the subject «Guarda tu cuenta de Punto Vecinal» to `supabase/config.toml` (design.md §8). Add the template to the production steps in `README.md`, in Spanish. Verify after `make supabase-stop` and `make supabase-start`: an `updateUser({ email })` on an anonymous session sends to the local inbox an email with that subject and the button «Guardar mi cuenta».

## 4. Frontend: Perfil and the saved name

- [x] 4.1 [frontend] Run `bun run generate:api` (after `make bundle`). Verify that `app/api/` exports `listMyReports` and that `bun run typecheck` passes.
- [x] 4.2 [frontend] In `stores/session.ts`, add `savedName` for any session, make `accountName` derive from it, and rename `saveAccountName` to `saveName`, updating `/auth/callback` (design.md §3). Verify with `bun run typecheck`, and in the browser that signing in with an account without a name still asks «¿Cómo quieres aparecer?» and that a Google account still shows its name.
- [x] 4.3 [frontend] In `ReportAuthorNameField.vue`, fill a blank name with `savedName` when a guest turns «Mostrar mi nombre o apodo» on (design.md §4). Verify in the browser, as a guest who saved «Rosa, del Jr. 3»: on Revisar and on «Sumarte a este reporte» the switch starts off, turning it on shows that name, it can be edited, and turning it off publishes as «Vecino anónimo».
- [x] 4.4 [frontend] Re-read the Figma frames `13 · Perfil` (`5514:1838`) and `13 · Perfil · con cuenta` (`5592:4294`) and their PC counterparts. Add «Nombre o apodo» and «Mis reportes · N» to `pages/profile.vue` (design.md §6), and invalidate `listMyReports` after publishing in `ReportStepReview.vue`. Verify in the browser at 390 px and on desktop:
  - a guest and an account each see their saved name in the field, and saving «Diego» changes the account header and the name of the next report, while earlier reports keep theirs;
  - a blank name is not saved and a Spanish message asks for it;
  - «Mis reportes» lists the neighbor's reports newest first with their status, opens a report on tap, shows the empty message with none, «Ver más» loads more past 20, and an API error shows «Reintentar»;
  - a report published right before opening Perfil is listed.

## 5. Frontend: saving the account

- [x] 5.1 [frontend] Add `linkEmail` and `EmailInUseError` to `stores/session.ts`, and make `login.vue` fill «Correo» from the `email` query (design.md §5). Verify with `bun run typecheck`.
- [x] 5.2 [frontend] Build `components/SaveAccountCard.vue` and show it in Perfil for guests only, with the id `guardar-cuenta` (design.md §6). Verify in the browser against the local stack:
  - a malformed email shows the Spanish validation message and sends nothing;
  - a valid email shows «Te enviamos un enlace a <correo>…» and the button is disabled while sending;
  - an email that already has an account shows «Ese correo ya tiene una cuenta.» and «Iniciar sesión» opens `/login` with that email filled in;
  - the card is not shown with an account.
- [x] 5.3 [frontend] Add `composables/useSaveAccountInvite.ts`, set it from `ReportStepReview.vue` and `useJoinReport.ts` for guests, and show the closable invitation on the report page; make Perfil scroll to and focus `#guardar-cuenta` (design.md §7). Verify in the browser, using Figma `09` (`5513:1804`) and `11` (`5551:2110`): «Guarda tu reporte» after a guest publishes, «Guarda tu seguimiento» after a guest joins (from the similar-reports dialog and from «Aportar»), «Guardar con correo» opens Perfil at the card, closing hides it, a reload does not show it again, and an account never sees it.

## 6. Integration

- [x] 6.1 [all] As a guest, save a name in Perfil, publish 2 reports, save the account with an email and open the link from the local inbox on the same browser. Verify that the account keeps the same user id (`GET /me`), is not asked for a name, uses the saved name, and that «Mis reportes» still shows both reports and the card is gone.
- [x] 6.2 [all] As another guest, ask to save the account with an email that already has an account, tap «Iniciar sesión» and finish the sign-in. Verify that the guest's reports moved to that account, as `account-login` defines.
- [x] 6.3 [all] Open a save-account link in another browser, and an expired or reused one. Verify that the other browser enters with the account, that the original browser shows the account after a token refresh or reload (else apply the fallback in design.md Risks), and that an expired link shows «Este enlace ya no funciona» while keeping the guest session.
- [x] 6.4 [all] Check every scenario of the change's specs not covered above, and run `openspec validate add-profile-and-save-account --strict`.

## Workflow follow-up

- Move PV-29 and PV-30 forward in Jira when the change is done.
- Archive the change with `/opsx:archive` after review.
