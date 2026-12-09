# Punto Vecinal

Plataforma de reportes ciudadanos para la Cooperativa Primavera, Comas (Lima). Los vecinos reportan problemas del barrio (por ejemplo, basura acumulada) con foto y ubicación, y los gestores de casos los derivan y les dan seguimiento.

Proyecto del curso Taller de Aplicaciones Sociales (UNMSM, 2026-II), desarrollado con Design Thinking.

## Stack

- **Frontend:** Nuxt con Nuxt UI (web responsiva)
- **API:** Go (capa HTTP generada con oapi-codegen y acceso a datos con sqlc)
- **Base de datos y autenticación:** Supabase (Postgres + PostGIS, Auth, RLS)
- **Archivos:** almacenamiento compatible con S3 (RustFS en local, cualquier proveedor S3 en producción), con links firmados
- **Embeddings:** Voyage AI

## Metodología

Desarrollo guiado por especificaciones (SDD) con OpenSpec, y contrato OpenAPI antes de implementar cada endpoint.

## Preparar el entorno de los agentes

El proyecto usa Codex y Claude Code con las mismas reglas (`AGENTS.md`) y los mismos servidores MCP (`.mcp.json` y `.codex/config.toml`).

1. Instalar OpenSpec (Node 20.19+): `npm install -g @fission-ai/openspec@latest`
2. Instalar CodeGraph: `npm i -g @colbymchenry/codegraph`
3. En la raíz del proyecto: `codegraph init`
4. Iniciar sesión en Figma y en Jira (Atlassian): `/mcp` en Claude Code, o `codex mcp login figma` y `codex mcp login atlassian` en Codex (en Codex, marca el proyecto como confiable).

## Inicio de sesión (Supabase Auth)

Los vecinos entran con un enlace por correo o con Google. En local, los correos no salen: se leen en `http://127.0.0.1:54324`.

### Google en local

1. En [Google Cloud Console](https://console.cloud.google.com/apis/credentials), crear un ID de cliente de OAuth de tipo «Aplicación web».
2. Como URI de redireccionamiento autorizado, poner `http://127.0.0.1:54321/auth/v1/callback`.
3. Copiar `supabase/.env.example` a `supabase/.env` y completar el ID y el secreto. Ese archivo no se sube a git.
4. Reiniciar Supabase desde `backend/`: `make supabase-stop` y `make supabase-start`.

Mientras la app de Google esté en estado «Prueba», solo pueden entrar los usuarios de prueba. Para que entre cualquier cuenta, publicarla (tipo de usuario «Externo»).

### Producción

`supabase/config.toml` configura solo el entorno local. En el panel del proyecto de Supabase, en **Authentication**:

- Activar el proveedor Google con su ID y secreto, y agregar en Google el URI `https://<proyecto>.supabase.co/auth/v1/callback`.
- En **URL Configuration**, poner el dominio de la app como *Site URL* y agregar `https://<dominio>/auth/callback` a las URL de redirección.
- Mantener activos el acceso anónimo y el registro por correo.
- Configurar el envío de correos con Brevo (ver abajo): el servicio de correo por defecto de Supabase solo envía 2 correos por hora y solo a los miembros del proyecto.

#### Correos con Brevo (plan gratis)

El plan gratis de [Brevo](https://www.brevo.com) permite unos 300 correos al día y no exige comprar un dominio. Revisa los límites vigentes en su página de precios.

1. Crear una cuenta en Brevo y esperar a que la aprueben para enviar.
2. En **Senders, Domains & Dedicated IPs › Senders**, agregar y verificar el remitente, por ejemplo un correo del proyecto. Con un remitente de Gmail, algunos correos pueden llegar a spam; un dominio propio verificado en Brevo lo mejora.
3. En **SMTP & API › SMTP**, copiar el servidor (`smtp-relay.brevo.com`), el puerto (`587`), el usuario (login SMTP) y generar una clave SMTP.
4. En Supabase, **Authentication › Emails › SMTP Settings**: activar *Custom SMTP* y poner esos datos. Como remitente, el correo verificado en el paso 2, con el nombre «Punto Vecinal».
5. En **Authentication › Emails › Templates**, en «Magic link» y en «Confirm signup»:
   - asunto: «Tu enlace para entrar a Punto Vecinal»;
   - cuerpo: pegar el contenido de `supabase/templates/magic_link.html`.

   Y en «Change email address» (es el correo para que un invitado guarde su cuenta; necesita que **Authentication › Sign In / Providers › Email › Confirm email** siga activado, si no Supabase guarda el correo sin enviar el enlace):
   - asunto: «Guarda tu cuenta de Punto Vecinal»;
   - cuerpo: pegar el contenido de `supabase/templates/save_account.html`.
6. En **Authentication › Rate Limits**, subir el límite de correos por hora: al activar el SMTP propio, Supabase lo deja en 30.

En local no hace falta nada de esto: los correos usan la misma plantilla y llegan a la bandeja de `http://127.0.0.1:54324`.

Antes de publicar el backend y el frontend, aplicar las migraciones de `supabase/migrations/`.

## Flujo de trabajo (SDD con OpenSpec)

Cada historia de usuario (HU) de Jira sigue este ciclo. En Claude Code se usan los comandos `/opsx:*`; en Codex, las skills del mismo nombre (por ejemplo, pidiéndole "usa openspec-propose").

1. **Explorar (opcional):** `/opsx:explore` si la HU tiene dudas. Solo conversa y lee código; no escribe nada.
2. **Proponer:** `/opsx:propose` con la clave de la HU, por ejemplo `/opsx:propose PV-12`. El agente lee la HU y sus criterios desde Jira; si no puede, pega su texto. El nombre del cambio incluye la clave. Crea `openspec/changes/<nombre>/` con `proposal.md`, `specs/` (requisitos y escenarios), `design.md` y `tasks.md`, y se detiene ahí.
3. **Revisar:** lee esos archivos, sobre todo los escenarios de `specs/` y el orden de `tasks.md`. Para corregir algo, `/opsx:update` con lo que quieres cambiar. Luego `openspec validate`.
4. **Implementar:** `/opsx:apply`. Sigue `tasks.md` y marca cada tarea. Si el cambio toca la API, primero actualiza el contrato en `openapi/` (módulos y esquemas) y regenera con `make generate-api` (desde `backend/`); si toca la base de datos, primero crea la migración y regenera con sqlc; después escribe el código.
5. **Probar y hacer commit:** revisa el resultado y pide el commit (los agentes no hacen commits por su cuenta). Usa la clave de Jira en la rama y el mensaje.
6. **Archivar:** `/opsx:archive`. Pasa los requisitos del cambio a `openspec/specs/` (la descripción vigente del sistema) y mueve el cambio a `openspec/changes/archive/`.

`/opsx:sync` solo pasa las specs a `openspec/specs/` sin archivar; normalmente no hace falta.

## Estado

En construcción.
