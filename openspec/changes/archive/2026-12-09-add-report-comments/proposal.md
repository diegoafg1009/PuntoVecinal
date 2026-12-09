# Proposal

## Why

A report can gather aportes, but neighbors have no lighter way to talk about the problem: an aporte is a contribution to the case and also marks «También me afecta». HU-17 (PV-26, «Comentar un reporte», EP-04 «Participación vecinal», Entrega 2) adds public comments under a report, open to any neighbor with or without an account, and no private messages. The report page already titles its list «Aportes y comentarios», and the Figma report frame shows the «Escribe un comentario» input that the participation change left out.

## What Changes

- **Comments.** A new operation adds a comment to a report: a text of 1 to 500 characters and an optional author name of up to 40 characters. Without a name it is public as «Vecino anónimo». The API records the session that wrote it and never reveals it. A comment does not mark «También me afecta» and does not change the affected count. One neighbor can add at most 20 comments in any 10 minutes (429 over that).
- **One conversation under the report.** A new operation lists a report's aportes and comments together, oldest first, paginated with a cursor. Each item says whether it is an aporte or a comment. The report detail also returns the number of comments.
- **Report page.** «Aportes y comentarios · N» counts both and lists both in one thread, each with its author («Vecino anónimo» when it has none) and date. Aportes keep their photo and show an «Aporte» label. Below the thread, «Escribe un comentario» and a send button add a comment. The name works as in «Sumarte»: a guest is anonymous unless they turn on «Mostrar mi nombre o apodo» (filled with their saved name); an account comments with its name unless it turns on «Comentar como anónimo». The new comment appears at the end of the thread.
- **No private messages.** There is no way to write to one neighbor; comments are only public under the report.
- **Guest activity.** Comments written as a guest move to the account on sign-in, like reports, aportes and support.
- Out of scope: editing or deleting comments, replies or mentions, reacting to comments, moderation of comments (the moderator panel does not exist yet), and notices about new comments (the follow-and-notices change decides that).

## Capabilities

### New Capabilities
- `report-comments`: public comments on a report. This covers adding a comment, its author name, the rate limit, the thread that lists aportes and comments together, and the comment input on the report page.

### Modified Capabilities
- `report-detail`: the API also returns the number of comments; «Aportes y comentarios · N» counts aportes and comments and shows them in one thread with the comment input.
- `account-login`: guest comments move to the account together with reports, aportes and support.

## Impact

- Contract: `openapi/modules/reports.yaml` gains `createReportComment` (`POST /reports/{id}/comments`) and `listReportThread` (`GET /reports/{id}/thread`); `Report` gains `commentCount`. `listReportContributions` stays as it is. Regenerates `backend/internal/reports/api/generated.go` and `frontend/app/api/`.
- Database: a migration adds `report_comments`. New queries in the `reports` module, and the guest transfer query in `auth` moves comments too.
- Backend: `internal/reports` (repository, service, handler) and `internal/auth/repository` (the claim transaction).
- Frontend: `pages/reports/[id]/index.vue`, `components/ReportContributions.vue` becomes the thread with the comment input, and `ReportAuthorNameField.vue` is reused for the name.
