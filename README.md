# Go Task Tracker API (`go-learning`)

A lightweight, stdlib-first REST API and CLI built over a 5-day **Java / Spring Boot → Go** learning track. It progresses from basic Go structs and error handling to a tested, race-free, SQLite-backed microservice packaged in a minimal distroless Docker image.

---

## Project Structure

```text
.
├── cmd/
│   ├── api/main.go              # HTTP server entrypoint (SQLite, env config, graceful shutdown, -healthcheck)
│   └── tracker/main.go          # CLI demo entrypoint (MemoryStore + Service)
├── internal/
│   ├── httpapi/
│   │   ├── handler.go           # net/http ServeMux routes, JSON helpers, centralized error mapping
│   │   ├── middleware.go        # Structured JSON request logging (log/slog) & panic recovery
│   │   └── handler_test.go      # In-memory HTTP tests using net/http/httptest
│   └── task/
│       ├── task.go              # Task domain model, sentinel errors, Store interface, thread-safe MemoryStore
│       ├── service.go           # Business logic & context-aware Stats via channels + select
│       ├── sqlite_store.go      # database/sql SQLite implementation + transactional CompleteAll
│       ├── service_test.go      # Table-driven unit tests, fake Store, and -race concurrency tests
│       └── sqlite_store_test.go # In-memory (:memory:) SQLite store & integration tests
├── main.go                      # Day 1 single-file starter (standalone reference)
├── Dockerfile                   # Multi-stage build (golang:1.26-alpine → distroless nonroot)
├── compose.yaml                 # Docker Compose setup with persistent volume & native healthcheck
├── .env.example                 # Sample environment variables for Compose
└── go.mod                       # Go 1.26 module + modernc.org/sqlite (pure-Go driver)
```

---

## Spring Boot → Go Concept Map (What This Repo Demonstrates)

| Spring Boot / Java | Go in This Repo | Where to Look |
| :--- | :--- | :--- |
| `@Service` / `@Autowired` | Explicit constructor injection in `main()` | [cmd/api/main.go](cmd/api/main.go), [internal/task/service.go](internal/task/service.go) |
| `implements Repository` | Implicit `Store` interface (`MemoryStore` / `SQLiteStore`) | [internal/task/task.go](internal/task/task.go), [internal/task/sqlite_store.go](internal/task/sqlite_store.go) |
| `@RestController` + Jackson | `net/http` `ServeMux` + `encoding/json` struct tags | [internal/httpapi/handler.go](internal/httpapi/handler.go) |
| `@RestControllerAdvice` | Tagless `switch` with `errors.Is` (`writeError`) | [internal/httpapi/handler.go](internal/httpapi/handler.go) |
| `OncePerRequestFilter` + SLF4J | `func(http.Handler) http.Handler` + `log/slog` | [internal/httpapi/middleware.go](internal/httpapi/middleware.go) |
| `@Transactional` | Explicit `db.BeginTx` + `defer tx.Rollback()` | [internal/task/sqlite_store.go](internal/task/sqlite_store.go) |
| `ReentrantReadWriteLock` | `sync.RWMutex` + `defer` | [internal/task/task.go](internal/task/task.go) |
| `MockMvc` / JUnit 5 / Mockito | `net/http/httptest`, table-driven tests, small fakes | [internal/httpapi/handler_test.go](internal/httpapi/handler_test.go), [internal/task/service_test.go](internal/task/service_test.go) |
| `server.shutdown=graceful` | `signal.NotifyContext` + `srv.Shutdown(ctx)` | [cmd/api/main.go](cmd/api/main.go) |

---

## Prerequisites

- **Go 1.26+** (no C compiler needed; `modernc.org/sqlite` is pure Go)
- **Docker & Docker Compose** (optional, for containerized runs)

---

## Running Locally

### HTTP API Server

```zsh
go run ./cmd/api
```

By default, the API listens on `:8080` and stores tasks in `./tasks.db`.

#### Environment Variables

| Variable | Default (Local) | Default (Docker / Compose) | Description |
| :--- | :--- | :--- | :--- |
| `PORT` | `8080` | `8080` | HTTP port to listen on |
| `DB_PATH` | `tasks.db` | `/data/tasks.db` | SQLite database file path |

### CLI Demo

```zsh
go run ./cmd/tracker
```

---

## API Endpoints

| Method | Path | Description | Success Status |
| :--- | :--- | :--- | :--- |
| `GET` | `/healthz` | Readiness check (pings SQLite with 1s timeout) | `200 OK` (`503` if DB unreachable) |
| `GET` | `/tasks` | List all tasks sorted by `id` ascending | `200 OK` |
| `GET` | `/tasks/stats` | Return `{total, done, pending}` counts (100ms timeout) | `200 OK` (`504` on timeout) |
| `POST` | `/tasks` | Create a task (`{"title": "..."}`) | `201 Created` (`400` on invalid input) |
| `POST` | `/tasks/{id}/complete` | Mark a task as completed | `200 OK` (`400` invalid ID, `404` missing) |
| `DELETE` | `/tasks/{id}` | Delete a task by ID | `204 No Content` (`400` invalid ID, `404` missing) |

### Example `curl` Commands

```zsh
# Healthcheck
curl -i http://localhost:8080/healthz

# Create a task
curl -i -X POST http://localhost:8080/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"Learn Go net/http"}'

# List tasks
curl -i http://localhost:8080/tasks

# Complete task #1
curl -i -X POST http://localhost:8080/tasks/1/complete

# Fetch stats
curl -i http://localhost:8080/tasks/stats

# Delete task #1
curl -i -X DELETE http://localhost:8080/tasks/1
```

---

## Testing & Quality Checks

```zsh
# Format check / format files
gofmt -w ./internal ./cmd

# Static analysis
go vet ./...

# Run all unit & HTTP tests with the Go race detector
go test -race -v ./...
```

---

## Running with Docker & Docker Compose

Start the API in the background with persistent SQLite storage (`tasks_data` volume) and built-in healthcheck (`-healthcheck` flag):

```zsh
# Optional: customize PORT or DB_PATH
cp .env.example .env

# Build and start
docker compose up --build -d

# Check container health and logs
docker compose ps
docker compose logs -f api

# Stop (SQLite data persists in the tasks_data volume)
docker compose down
```
