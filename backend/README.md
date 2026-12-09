# Project punto-vecinal

API en Go de Punto Vecinal, la plataforma de reportes ciudadanos de la Cooperativa Primavera (Comas, Lima). Los vecinos reportan problemas del barrio con foto y ubicación, apoyan los reportes de otros con "También me afecta", y los gestores de casos los derivan a la entidad responsable y actualizan su estado.

- **HTTP:** router chi con la capa generada por oapi-codegen por módulo (`internal/<módulo>/api/generated.go`), a partir del contrato dividido en `openapi/` (raíz del repositorio) y empaquetado con Redocly CLI en `openapi/dist/openapi.yaml`.
- **Datos:** Supabase Postgres (PostGIS y pgvector), con acceso generado por sqlc desde las migraciones de `supabase/migrations/`.
- **Autenticación:** JWT de Supabase Auth, verificado en cada petición protegida (ver [Autenticación](#autenticación)).
- **Archivos y embeddings:** almacenamiento compatible con S3 (RustFS en local con `make storage-start`, cualquier proveedor S3 en producción; se elige solo con las variables `S3_*`) y Voyage AI.
- **Configuración:** variables de entorno con respaldo en `.env` (viper); ver `.env.example`.

## Autenticación

El inicio de sesión, el registro y el refresco del token los resuelve Supabase Auth directamente desde el cliente (incluida la sesión anónima del vecino sin cuenta); la API no tiene endpoints para eso. La API solo valida el token:

- Toda operación del contrato (`openapi/`) exige `Authorization: Bearer <access_token>` salvo las que declaran `security: []` (hoy, `GET /healthz`). Una operación nueva queda protegida por defecto.
- El token se verifica con las claves públicas de `SUPABASE_JWKSURL` (firma, expiración, emisor `SUPABASE_URL/auth/v1` y audiencia `authenticated`). Un token ausente, vencido o inválido responde `401`.
- `GET /me` devuelve `{ "id": "<uuid>", "isAnonymous": bool }` del token verificado. El `id` no cambia al refrescar el token.
- `GET /categories` devuelve las cinco categorías fijas de los reportes, en orden, como `[{ "slug": "limpieza", "label": "Limpieza" }, ...]`.
- `POST /reports` publica un reporte (multipart, de 1 a 3 fotos) y `GET /reports/{id}` lo devuelve con sus fotos como links firmados que vencen en una hora.
- `S3_ENDPOINT`, `S3_BUCKET`, `S3_ACCESSKEY` y `S3_SECRETKEY` también son obligatorias (valores de RustFS local en `.env.example`).
- `SUPABASE_URL` y `SUPABASE_JWKSURL` son obligatorias: sin ellas la API no arranca (valores locales en `.env.example`).
- Para probar en local con la pila de Supabase en marcha (`make supabase-start`), con `ANON_KEY` de `make supabase-status`:

  ```bash
  curl -s -X POST http://127.0.0.1:54321/auth/v1/signup -H "apikey: $ANON_KEY" -H "Content-Type: application/json" -d '{}'   # devuelve access_token
  curl -s localhost:8080/me -H "Authorization: Bearer $ACCESS_TOKEN"
  ```

## Getting Started

These instructions will get you a copy of the project up and running on your local machine for development and testing purposes. See deployment for notes on how to deploy the project on a live system.

## MakeFile

Run build make command with tests
```bash
make all
```

Build the application
```bash
make build
```

Run the application
```bash
make run
```
Create DB container
```bash
make docker-run
```

Shutdown DB Container
```bash
make docker-down
```

DB Integrations Test:
```bash
make itest
```

Live reload the application:
```bash
make watch
```

Run the test suite:
```bash
make test
```

Clean up binary from the last build:
```bash
make clean
```

## Avisos: correo y notificaciones web

- **Correo (SMTP).** En producción usa un proveedor transaccional (con SPF/DKIM configurados) y define `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD` y `SMTP_FROM`. Sin `SMTP_HOST` no se envía ningún correo y el resto funciona. En local, Supabase expone Mailpit en `127.0.0.1:54325` (bandeja en http://127.0.0.1:54324).
- **Enlace para dejar de recibir correos.** `EMAIL_UNSUBSCRIBESECRET` firma el enlace y es obligatorio si `SMTP_HOST` está definido. Genera uno con `openssl rand -hex 32`; cambiarlo invalida los enlaces ya enviados. `APP_PUBLICURL` y `API_PUBLICURL` son las direcciones públicas de la web y de la API.
- **Notificaciones web (VAPID).** Genera el par de claves una sola vez con `npx web-push generate-vapid-keys` y define `WEBPUSH_PUBLICKEY`, `WEBPUSH_PRIVATEKEY` y `WEBPUSH_SUBJECT` (un `mailto:`). Sin claves las notificaciones web quedan desactivadas.
