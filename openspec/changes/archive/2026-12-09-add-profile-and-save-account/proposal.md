# Proposal

## Why

Perfil today only shows who the neighbor is and lets them sign in or out (HU-19). Neighbors cannot see what they published, change the name they publish with, or keep their guest session if they change phones or clear the browser. HU-20 (PV-29, «Ver mi perfil») and HU-21 (PV-30, «Guardar mi cuenta con un correo») close those gaps for Entrega 2.

## What Changes

- **Perfil (HU-20)**, following Figma `13 · Perfil` and `13 · Perfil · con cuenta`:
  - A «Nombre o apodo» field, for guests and accounts. What is saved there is used for what the neighbor publishes or joins later.
  - «Mis reportes · N»: the reports the neighbor published, newest first, each with its title and status, opening the report.
  - The «Ajustes» section in the Figma account frame is not part of this change.
- **API:** a new operation `GET /me/reports` that lists the caller's own reports (any session, anonymous or with an account).
- **Saved name on Revisar and Sumarte:** for a guest, the switch «Mostrar mi nombre o apodo» stays off by default (HU-11). Turning it on fills the field with the name saved in Perfil. Accounts keep using their account name, which Perfil can now change.
- **Save the account with an email (HU-21):**
  - Perfil shows the guest a «Guarda tu cuenta» card with an email field and «Enviar enlace». It is not shown to a neighbor with an account.
  - Opening the link turns the guest session into an account with that email, with no password and the **same user id**, so everything the guest did stays theirs with nothing to move.
  - If the email already belongs to an account, the app says so and offers «Iniciar sesión», which uses the existing sign-in and guest move (`account-login`).
  - The confirmation email is in Spanish.
- **Notice on the report page:** right after a guest publishes or joins a report, the report page shows a dismissable notice («Guarda tu reporte» / «Guarda tu seguimiento») with «Guardar con correo», which opens Perfil's card. It is never shown to a neighbor with an account.

## Capabilities

### New Capabilities
- `account-linking`: turning a guest session into an account by confirming an email, keeping the same user id, including the email in Spanish and the case where the email already has an account.

### Modified Capabilities
- `profile`: adds the name field, «Mis reportes», the «Guarda tu cuenta» card and the API that lists the caller's reports.
- `report-detail`: adds the dismissable invitation to save the account after publishing or joining as a guest.
- `report-creation`: a guest's saved name fills the name field on Revisar when they turn on «Mostrar mi nombre o apodo».
- `similar-reports`: the same for the join screen («Sumarte a este reporte»).

## Impact

- **Contract:** `openapi/modules/reports.yaml` gains `listMyReports` (`GET /me/reports`) and its schemas; `openapi/openapi.yaml` references the path.
- **Backend:** `reports` module (query, repository, service, handler and tests). No migration: `reports.author_id` already records the publishing user.
- **Frontend:** `pages/profile.vue`, `stores/session.ts` (saved name for any session, `linkEmail`), `components/ReportAuthorNameField.vue`, the report page, `ReportStepReview.vue` and `useJoinReport.ts` (to show the notice), `pages/auth/callback.vue` (return from the confirmation link).
- **Supabase:** a Spanish `email_change` template in `supabase/templates/` and `config.toml`; the same template set up in the production dashboard.
- **Docs:** `backend/AGENTS.md` no longer says that HU-21 is not built.
