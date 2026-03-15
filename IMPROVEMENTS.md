# Improvements for go-task-api

This document lists improvements: **implemented** (done in this pass) and **suggested** (next steps).

---

## Implemented

- **Health endpoint** – `GET /health` returns `{"status":"ok"}` for liveness/readiness (e.g. Docker, Kubernetes). No auth required.
- **GET /auth/me returns full user** – Uses `AuthService.GetUser(id)`; response includes `id`, `email`, `created_at`, `updated_at` (password never sent; `User` has `json:"-"` on `Password`).
- **Duplicate email on register** – Service checks `GetByEmail` before create; returns `ErrEmailExists`. Handler responds with **409 Conflict** and message `"email already registered"`.
- **Consistent JSON error responses** – New `internal/httputil` package with `JSONError(w, code, message)` and `JSON(w, code, v)` so all responses use `Content-Type: application/json`. Auth handler updated to use it.
- **Config warning** – If `JWT_SECRET` is the default value, a warning is logged at startup. Reminder to set a strong secret in production.
- **DB connection pool** – `SetMaxOpenConns(25)` and `SetMaxIdleConns(5)` in `main.go` to avoid opening too many connections and to reuse idle ones.

---

## Suggested (next steps)

### Validation

- **Email format** – Validate email (e.g. regex or `net/mail.ParseAddress`) on register and optionally on login.
- **Password strength** – Enforce minimum length and optionally complexity on register.
- **Task status/priority** – Validate enum values in handlers (e.g. `todo`/`in_progress`/`done`, `low`/`medium`/`high`) and return 400 with a clear message for invalid values.
- **Input size** – Use `http.MaxBytesReader` to limit request body size (e.g. 1MB) to reduce DoS risk.

### API & UX

- **Migrate remaining handlers to httputil** – Use `httputil.JSONError` / `httputil.JSON` in project and task handlers so every error response is JSON with correct Content-Type.
- **Pagination** – Add `limit`/`offset` or `page`/`page_size` to list endpoints (projects, tasks) for large datasets.
- **Sorting** – Allow ordering for task list (e.g. by `due_date`, `created_at`, `priority`).

### Reliability & operations

- **Structured logging** – Use `log/slog` (Go 1.21+) with levels and optional JSON output for production.
- **Health with DB check** – Optionally extend `GET /health` to ping the database and return 503 if DB is down (for readiness).
- **Graceful shutdown** – Already in place; consider canceling in-flight request context on shutdown so handlers can stop work cleanly.
- **Migration runner** – Integrate a migration tool (e.g. golang-migrate) so migrations run in a controlled way (CLI or startup) instead of only via Postgres init script.

### Security & production

- **TLS** – Serve over HTTPS in production (reverse proxy or `ListenAndServeTLS`).
- **Rate limiting** – Per-IP or per-user limits on auth and/or API to reduce abuse.
- **Fail on weak JWT_SECRET in prod** – In production, exit with an error if `JWT_SECRET` is still the default (e.g. detect via `ENV=production` or explicit flag).

### Testing

- **Unit tests for services** – Use interfaces and mocks for repositories; test auth (duplicate email, invalid login), project/task authorization.
- **Handler tests** – Table-driven tests with `httptest`; assert status codes and JSON body for success and error cases.
- **Integration tests** – Test against a real Postgres (e.g. testcontainers or CI Postgres service).

---

## Summary

| Area        | Done                                      | Suggested                                      |
|------------|--------------------------------------------|------------------------------------------------|
| Health     | GET /health, no auth                       | Optional DB ping in health                     |
| Auth       | Full /auth/me, duplicate-email handling   | Email/password validation, rate limit           |
| Responses  | httputil for auth, JSON errors             | Use httputil in project/task handlers           |
| Config/DB   | JWT warning, connection pool               | Fail on default secret in prod                  |
| Production | -                                          | TLS, rate limit, structured logging, migrations |
