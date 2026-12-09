# Proposal

## Why

Today every neighbor uses an anonymous session that lives only on one device: «Ya tengo una cuenta» on the welcome screen shows «Próximamente», and clearing the browser or changing phone loses everything they published. HU-19 (PV-28, «Iniciar sesión», epic EP-05 «Cuenta del vecino», Entrega 2) lets a neighbor sign in with their email or with Google, so they can see their reports from any device. It also lets them publish and join with their account's name.

## What Changes

- **Sign-in screen.** «Ya tengo una cuenta» on the welcome screen opens «Iniciar sesión» (Figma frame 00b) instead of «Próximamente». The screen has a «Correo» field with «Enviarme un enlace», «o», «Continuar con Google», and the note «Sin contraseña: te llega un enlace al correo. Si ya publicaste como invitado en este dispositivo, esos reportes pasan a tu cuenta.». Sign-in, sign-up and sessions stay in Supabase Auth, through a magic link (no password) or Google OAuth. Signing in with an email or a Google account that has no account yet creates one.
- **Sign-in email in Spanish.** The email with the link uses our own Spanish template instead of Supabase's English default. In production it is sent through Brevo's free plan, set up as Supabase's custom SMTP, because Supabase's default email service only reaches the project's own team.
- **Return from the link or Google.** A callback screen finishes the sign-in. If the link expired or was already used, it shows a message in Spanish with the option to try again.
- **Guest reports move to the account.** When a neighbor with an anonymous session on this device signs in, their reports, aportes and «También me afecta» marks move to the account. Before sign-in starts, the API issues a one-time, short-lived transfer ticket for the anonymous session. The app keeps it on the device, and after sign-in it hands the ticket to the API, which moves everything in one transaction. Two new API operations in the `auth` module do this, with a new table for the tickets.
- **Account name.** Publishing and joining use the account's name, which is stored in the Supabase user metadata. Google accounts start with the name Google gives. After the first sign-in of an account with no name (an email account), the app asks once «¿Cómo quieres aparecer?» and saves the answer. Editing the name later is HU-20.
- **Revisar and Sumarte with an account (Figma 08b and 10b).** With an account, step 3 of Reportar and «Sumarte a este reporte» show the avatar, the account name and «Se publica con los datos de tu cuenta.» / «Te sumas con los datos de tu cuenta.», plus the switch «Reportar como anónimo» / «Sumarme como anónimo», off by default. With it off, the app sends the account name as the author name; with it on, it sends none. Neighbors without an account keep «Mostrar mi nombre o apodo». The publish and aporte API operations do not change.
- **Minimal Perfil.** Perfil stops showing «Próximamente». With an account, it shows the avatar, the name, «<correo> · cuenta guardada» and «Cerrar sesión». Without an account, it shows «Vecino anónimo», «Sesión solo en este celular» and «Iniciar sesión».
- **Sign out.** «Cerrar sesión» ends the Supabase session, forgets this device's cached data and the report draft, and shows the welcome screen, as a neighbor without a session.
- **Out of scope:**
  - From Perfil (Figma 13): «Nombre o apodo», «Mis reportes» and «Ajustes» (HU-20, other stories), and the «Guarda tu cuenta» card and the alert after publishing (HU-21).
  - Linking an email to the anonymous session without changing user id (HU-21).
  - Email and web notifications.
  - Deleting the left-over anonymous user after a transfer.

## Capabilities

### New Capabilities
- `account-login`: signing in with an email link or Google, the callback screen, the one-time name prompt, moving a guest session's reports, aportes and support to the account (app and API), and signing out.
- `profile`: the Perfil screen. This change adds the identity header and the «Iniciar sesión» or «Cerrar sesión» action; HU-20 will add the rest.

### Modified Capabilities
- `app-entry`: «Ya tengo una cuenta» opens the sign-in screen instead of «Próximamente». The sign-in screens are reachable without a session, and a returning neighbor with an account enters directly.
- `app-navigation`: Perfil no longer shows «Próximamente».
- `report-creation`: with an account, step 3 publishes with the account name unless «Reportar como anónimo» is on.
- `similar-reports`: with an account, joining uses the account name unless «Sumarme como anónimo» is on.
- `report-contributions`: «Aportar» opens the join screen with the account variant when the neighbor has an account.

## Impact

- **Contract:** `openapi/modules/auth.yaml` gains `POST /me/guest-transfers` and `POST /me/guest-transfers/claim`, referenced from `openapi/openapi.yaml`.
- **Database:** a new migration adds `public.guest_transfers`.
- **Backend:**
  - The `auth` module gains a service with its first repository, a new sqlc entry for `internal/auth/repository`. That repository updates `reports`, `report_contributions` and `report_supports`.
  - `main.go` and `httpserver` pass the database to `auth.Register`.
- **Frontend:**
  - New pages: `/login` and `/auth/callback`.
  - Changes to the session store (sign in, sign out, account name), the global auth middleware, `welcome.vue`, `profile.vue`, `ReportAuthorNameField` (used by `ReportStepReview` and `ReportJoin`), and the regenerated API client.
- **Supabase config:** the Google provider (`[auth.external.google]`, with the client id and secret from the environment), the redirect URLs for `/auth/callback`, and new variables documented in `.env.example`.
- **Docs:** `backend/AGENTS.md` describes the new `auth` operations and the transfer.
