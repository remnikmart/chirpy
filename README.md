# Chirpy API Server

Small Go server for posting and reading short "chirps" (micro-posts). It's a guided Boot.dev project. This document describes how to run the server, required environment variables, endpoints, authentication, and example requests.

## Requirements

- Go 1.25+ (see `go.mod`) 
- PostgreSQL database
- `goose` DB migration tool to apply SQL schema
- (Optional) `sqlc` if you plan to regenerate query code

## Environment

Create a `.env` file or set environment variables in your shell:

```env
DB_URL=postgres://user:pass@localhost:5432/chirpy?sslmode=disable
PLATFORM=dev       # dev | prod
SECRET=your-secret # used to sign JWT access tokens
POLKA_KEY=your-polka-key # used for webhook API key checks
```

Notes:
- `PLATFORM` controls whether admin DB reset is allowed (only `dev`).
- `SECRET` must be kept secret for production.

## Start the server

From the repository root:

```bash
go build -o chirpy && ./chirpy
```

The server listens on port **8080** by default (configured in `main.go`).

Static UI files are served at `/app/` (from the `app/` folder).

## Database / Migrations

SQL schema files are in `sql/schema/`. Apply them to your Postgres database with the `goose` migration tool. Example:
```bash
export DB_URL="postgres://user:pass@localhost:5432/chirpy?sslmode=disable"
goose postgres $DB_URL up
```

## API Overview

Base URL: `http://localhost:8080`

All JSON endpoints use `Content-Type: application/json` when appropriate.

### Public

- GET /api/healthz
  - Returns: `OK` (plain text)

- GET /api/metrics
  - Returns: `Hits: <number>` (text)

- POST /api/reset
  - Resets the file server hits counter

- GET /admin/metrics
  - Returns a simple HTML admin page showing file hits

- POST /admin/reset
  - Resets DB user data **only when** `PLATFORM=dev` (403 otherwise)

### Users (Authentication)

- POST /api/users
  - Create user
  - Request body (JSON):
    ```json
    {"email":"you@example.com","password":"secret"}
    ```
  - Response: 201 with user data (token fields are empty on create)

- PUT /api/users
  - Update user (requires Authorization header `Bearer <access-token>`)
  - Request body: same as create

- POST /api/login
  - Authenticate a user
  - Request body (JSON):
    ```json
    {"email":"you@example.com","password":"secret","expires_in_seconds":3600}
    ```
  - Response: 200 with JSON containing `token` (JWT) and `refresh_token` (opaque string)

- POST /api/refresh
  - Refresh access token using a refresh token
  - Requires header: `Authorization: Bearer <refresh-token>`
  - Response: `{"token":"<new-access-token>"}`

- POST /api/revoke
  - Revoke a refresh token
  - Requires header: `Authorization: Bearer <refresh-token>`
  - Response: 204 No Content

Authentication details:

- Access Token: JWT signed with `SECRET` (sent in `Authorization: Bearer <token>` header)
- Refresh Token: opaque string stored in DB; passed in `Authorization: Bearer <token>` for refresh/revoke endpoints

### Chirps

- POST /api/chirps
  - Create a chirp (requires Authorization: Bearer <access-token>)
  - Request body:
    ```json
    {"body":"Hello, world!"}
    ```
  - Response: 201 with chirp object

- GET /api/chirps
  - Get all chirps
  - Optional query params:
    - `author_id=<uuid>` to filter by author
    - `sort=desc` to order by newest first
  - Response: JSON array of chirps

- GET /api/chirps/{chirp_id}
  - Fetch a single chirp by ID

- DELETE /api/chirps/{chirp_id}
  - Delete a chirp (requires Authorization header). Only the chirp owner may delete it. Returns 204 on success.

Chirp JSON shapes (examples):

- Create request:
```json
{ "body": "some text" }
```

- Chirp response:
```json
{
  "id": "uuid",
  "created_at": "2025-12-25T10:00:00Z",
  "updated_at": "2025-12-25T10:00:00Z",
  "body": "some text",
  "user_id": "uuid"
}
```

### Webhooks

- POST /api/polka/webhooks
  - Used by an external service (Polka) to notify of user upgrades
  - Requires header: `Authorization: ApiKey <POLKA_KEY>`
  - Request body example:
    ```json
    {"event": "user.upgraded", "data": {"user_id": "<uuid>"}}
    ```
  - If event type is not `user.upgraded`, the server returns 204; on `user.upgraded` it sets `is_chirpy_red` true on the user and returns 204

## Examples (curl)

Login and create a chirp:

```bash
# create
curl -X POST -H "Content-Type: application/json" -d '{"email":"a@b.com","password":"p"}' http://localhost:8080/api/users

# login
curl -X POST -H "Content-Type: application/json" -d '{"email":"a@b.com","password":"p"}' http://localhost:8080/api/login
# response contains token and refresh_token

# create chirp
curl -X POST -H "Authorization: Bearer <token>" -H "Content-Type: application/json" -d '{"body":"hello"}' http://localhost:8080/api/chirps

# get chirps
curl http://localhost:8080/api/chirps?sort=desc

# webhook example
curl -X POST -H "Authorization: ApiKey <POLKA_KEY>" -H "Content-Type: application/json" \
  -d '{"event":"user.upgraded","data":{"user_id":"<uuid>"}}' \
  http://localhost:8080/api/polka/webhooks
```

## Testing

Run tests with:

```bash
go test ./...
```

## Notes & Tips

- Keep `SECRET` and `POLKA_KEY` out of version control.
- The server uses simple in-memory counters for file hits and stores refresh tokens in Postgres.
- As a migration tool consider `goose`.
