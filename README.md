# go-task-api

A production-grade task management REST API in Go with JWT authentication, projects, tasks, Postgres, and clean architecture.

## Overview

- **Authentication**: Register, login, JWT-based auth; protected routes require `Authorization: Bearer <token>`.
- **Entities**: Users, Projects, Tasks. Projects belong to a user; tasks belong to a project.
- **CRUD**: Full create/read/update/delete for projects and tasks; list with optional filtering for tasks (status, priority, due date).
- **Stack**: Go 1.22+, PostgreSQL, standard library `net/http` with Go 1.22 ServeMux (method + path routing).
- **Quality**: Config from env, graceful shutdown, logging middleware, validation in handlers, migrations, unit test skeletons, Docker + docker-compose.

## Architecture

```
cmd/api/main.go          → entrypoint, wiring, server
internal/
  config/                → load from env (.env optional)
  models/                → User, Project, Task + input/filter DTOs
  repositories/          → DB access (users, projects, tasks)
  services/              → business logic (auth, project, task)
  handlers/              → HTTP handlers (auth, project, task)
  middleware/            → auth (JWT), logging
  routes/                → route registration and path param extraction
migrations/              → SQL up/down (init schema)
```

- **Handlers** decode JSON, call **services**, write JSON/status.
- **Services** enforce authorization (e.g. project/task belongs to user) and call **repositories**.
- **Repositories** perform SQL; no business logic.

## Installation

1. **Prerequisites**: Go 1.22+, PostgreSQL (or use Docker only).

2. **Clone and install deps**:
   ```bash
   cd go-task-api
   go mod download
   ```

3. **Environment**: Copy `.env.example` to `.env` and set at least:
   - `DB_*` for Postgres
   - `JWT_SECRET` (use a strong secret in production)
   - Optional: `PORT`, `JWT_EXPIRY_HOURS`

4. **Database**: Run the initial migration (e.g. apply `migrations/000001_init_schema.up.sql` with your Postgres client), or use Docker (see below).

5. **Run the API**:
   ```bash
   go run ./cmd/api
   ```
   Server listens on `PORT` (default `8080`).

## Running with Docker

- **Start API + Postgres** (migration runs automatically via `docker-entrypoint-initdb.d`):
  ```bash
  docker-compose up --build
  ```
  API: `http://localhost:8080`, Postgres: `localhost:5432`.

- **Run tests** (optional, from host):
  ```bash
  go test ./...
  ```

## API routes

| Method   | Path                     | Auth   | Description                    |
|----------|--------------------------|--------|--------------------------------|
| GET      | /health                  | No     | Health check; returns `{"status":"ok"}` |
| POST     | /auth/register           | No     | Register user (email, password); 409 if email exists |
| POST     | /auth/login              | No     | Login; returns JWT + user      |
| GET      | /auth/me                 | Yes    | Current user (full user object) |
| GET      | /projects                | Yes    | List current user's projects   |
| POST     | /projects                | Yes    | Create project                 |
| GET      | /projects/{id}           | Yes    | Get project                    |
| PUT      | /projects/{id}           | Yes    | Update project                 |
| DELETE   | /projects/{id}           | Yes    | Delete project                 |
| GET      | /projects/{id}/tasks     | Yes    | List tasks (optional filters)  |
| POST     | /projects/{id}/tasks     | Yes    | Create task                    |
| GET      | /tasks/{id}              | Yes    | Get task                       |
| PUT      | /tasks/{id}              | Yes    | Update task                    |
| DELETE   | /tasks/{id}              | Yes    | Delete task                    |

**Task list query params** (optional): `status`, `priority`, `due_before`, `due_after` (RFC3339).  
**Auth header**: `Authorization: Bearer <jwt>`.

## Conventions / style

- **Layout**: Standard Go project layout; `internal/` for app code, `cmd/api` for main.
- **Errors**: Handlers return JSON `{"error":"..."}` and appropriate HTTP status (4xx/5xx).
- **Validation**: Input validation in handlers (required fields, format); services assume valid input for business rules.
- **IDs**: Integer IDs in path (`/projects/1`, `/tasks/2`); invalid IDs return 400.
- **Formatting**: `gofmt`; run `go build ./...` and `go test ./...` before commits.

## Next steps

See **LEARNINGS.md** for architecture notes and follow-ups. Suggested next steps:

1. Add request validation (e.g. email format, password strength, task status/priority enums).
2. Implement a proper migration runner (e.g. golang-migrate) and run migrations on startup or via CLI.
3. Expand unit tests (mocks for repositories, table-driven handler tests).
4. Add `GET /auth/me` to return full user (e.g. inject UserRepository into AuthHandler or AuthService).
5. Harden production: TLS, rate limiting, structured logging, health check endpoint.
