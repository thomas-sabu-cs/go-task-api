# LEARNINGS.md

Document mistakes, miscommunications, architecture decisions, and things we learned while building **go-task-api**. Update this file as we go.

---

## Purpose of this file

- **Mistakes Cursor (or the AI) made**: What was wrong and how we fixed it.
- **Miscommunications and fixes**: When the intent wasn’t clear and how we aligned.
- **Architecture decisions and reasoning**: Why we chose certain patterns (e.g. handler → service → repository, JWT in middleware, etc.).
- **Learnings**: About Go, SQL, APIs, debugging, and the codebase.

---

## Template entries (replace with real notes)

### Mistakes / bugs fixed

- **Task repository placeholders**: Dynamic SQL in `task_repository.go` built placeholders with `string(rune('0'+argNum))`, which only works for 1–9 and breaks for 10+. Fixed by using `strconv.Itoa(argNum)` for correct `$2`, `$3`, … `$10`, etc.
- *(Add new items above this line)*

### Miscommunications

- *Example: “We clarified that ‘migrations’ meant both the SQL files and a way to run them. For the first version we only added SQL; migration runner is a documented next step.”*
- *(Add new items above this line)*

### Architecture decisions

- **Auth middleware**: Auth is implemented as a single middleware that skips only `POST /auth/register` and `POST /auth/login`. All other routes require a valid JWT. User ID is stored in request context (`middleware.UserIDKey`) and read by handlers via `middleware.GetUserID(ctx)`.
- **Layered flow**: Handlers → Services → Repositories. Authorization (e.g. “does this project belong to this user?”) lives in services; repositories are pure persistence.
- *(Add new items above this line)*

### Go / SQL / API / debugging

- **Go 1.22 ServeMux**: Supports method and path patterns like `GET /projects/{id}` and `POST /projects/{id}/tasks`. Path parameters are available via `r.PathValue("id")`.
- *(Add new items above this line)*

---

*Last updated: initial scaffold.*
