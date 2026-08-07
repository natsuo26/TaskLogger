# Task Logging Service — Go Learning Project

## Context

This is a brand-new backend service, built from scratch as a vehicle for learning Go. The project currently contains nothing but `go.mod` (module `example.com/taskLoggerService`, Go 1.26.3) — a completely greenfield build.

The service logs "tasks" (work items) into a CSV file (no database, by design, for now) and exposes a JSON HTTP API that a separate UI will consume later. Because the primary goal is *learning Go*, the code should be written with heavier-than-usual explanatory comments — an intentional exception to normal "don't over-comment" style — calling out Go idioms, standard-library choices, and common gotchas as they come up, not just describing what the code does.

The domain model and endpoint set were refined through discussion:
- Every field except `IssueId` (the immutable key) is patchable after creation.
- `PRLink` is actually a **list** of links (a task can accumulate multiple PRs over its life), updated by appending one at a time.
- `IssueType` is a new required closed-enum field (`Defect`, `Maintenance`, `Action`, `Story`, `Spike`), alongside a new required `Title` string.
- Each patchable field gets its **own dedicated endpoint** (not one combined partial-update endpoint) — deliberately chosen because it keeps each handler doing exactly one thing, which is easier to follow as a Go beginner.

## Architecture

Layered, stdlib-only design (Go 1.22+ `http.ServeMux` supports method+path-pattern routing, so no third-party router is needed — keeps the dependency footprint at zero, which is good for a learner):

```
task logging service/
├── go.mod
├── cmd/
│   └── server/
│       └── main.go              # composition root: wiring + startup
├── internal/
│   ├── task/
│   │   ├── task.go              # domain model: Task, Status, IssueType
│   │   └── errors.go            # domain sentinel errors (ErrInvalidStatus, ErrInvalidIssueType, ErrInvalidTitle, ErrInvalidPRLink)
│   ├── store/
│   │   ├── store.go             # Store interface + persistence sentinel errors (ErrNotFound, ErrAlreadyExists)
│   │   └── csvstore/
│   │       └── csvstore.go      # CSV-backed implementation
│   ├── service/
│   │   └── service.go           # business rules layer
│   └── httpapi/
│       ├── dto.go               # request JSON shapes + error response shape
│       ├── handlers.go          # HTTP handlers, JSON encode/decode, error mapping
│       └── router.go            # ServeMux route table
└── data/
    └── tasks.csv                # created at runtime
```

`internal/` is used deliberately: Go's compiler refuses imports of `internal/` packages from outside this module — the idiomatic way to say "this is this service's own implementation detail," appropriate since nothing here is meant to be a reusable library.

## Domain Model — `internal/task/task.go`

```go
type Status string
const (
    StatusInWork    Status = "inWork"
    StatusImpeded   Status = "impeded"
    StatusRejected  Status = "rejected"
    StatusTesting   Status = "testing"
    StatusCompleted Status = "completed"
)
func (s Status) Valid() bool

type IssueType string
const (
    IssueTypeDefect      IssueType = "Defect"
    IssueTypeMaintenance IssueType = "Maintenance"
    IssueTypeAction      IssueType = "Action"
    IssueTypeStory       IssueType = "Story"
    IssueTypeSpike       IssueType = "Spike"
)
func (t IssueType) Valid() bool

type Task struct {
    IssueID           string     `json:"issueId"`
    IssueType         IssueType  `json:"issueType"`
    Title             string     `json:"title"`
    Status            Status     `json:"status"`
    PRLinks           []string   `json:"prLinks,omitempty"`
    DateOfLogCreation time.Time  `json:"dateOfLogCreation"`
    DateOfCompletion  *time.Time `json:"dateOfCompletion,omitempty"`
}
```

Teaching comments to place here:
- `Status`/`IssueType` as **defined string types** (not bare `string`, not `iota` ints) is Go's idiomatic "enum": compile-time type safety, human-readable in JSON/CSV, and a single `Valid()` method per type as the one place membership is checked.
- `DateOfCompletion *time.Time`: a pointer is the idiom for an optional/nullable timestamp, since `time.Time{}` is itself a valid (if odd) date and can't double as an "unset" sentinel. `nil` means "not completed yet"; paired with `json:"...,omitempty"` it serializes as an absent field rather than `"0001-01-01T00:00:00Z"`.
- `PRLinks []string`: a nil/empty slice naturally represents "no PRs yet" — no need for a pointer here, since a slice's zero value (`nil`) already round-trips through JSON as `[]`/absent with `omitempty`.
- Struct tags (`json:"..."`) decouple wire format (camelCase, JS-frontend-friendly) from Go's exported PascalCase field names.

`internal/task/errors.go`: sentinel errors `ErrInvalidStatus`, `ErrInvalidIssueType`, `ErrInvalidTitle`, `ErrInvalidPRLink` — package-level `error` values meant to be compared with `errors.Is`, the standard Go 1.13+ idiom (paired with `fmt.Errorf("...: %w", err)` wrapping), not string-matching.

## Store Layer

### `internal/store/store.go`

```go
var (
    ErrNotFound      = errors.New("store: task not found")
    ErrAlreadyExists = errors.New("store: task already exists")
)

// UpdateFunc mutates a copy of the stored task; returning an error aborts
// the update and nothing is persisted.
type UpdateFunc func(t *task.Task) error

type Store interface {
    Create(t task.Task) error
    Get(issueID string) (task.Task, error)
    List() ([]task.Task, error)
    Update(issueID string, fn UpdateFunc) (task.Task, error)
}
```

`Update` takes a **callback**, not a separate Get-then-Save pair. Reasoning worth commenting inline: if the service instead did `store.Get(id)` → mutate in Go → `store.Save(t)`, two concurrent requests updating the same task could interleave between the Get and the Save (a TOCTOU/lost-update race). Passing a closure lets the store hold its lock for the entire read-modify-write cycle. This one `Update` method backs *all* of: status change, title change, issue-type change, and PR-link append — each service method just supplies a different closure.

### `internal/store/csvstore/csvstore.go`

```go
type CSVStore struct {
    mu   sync.RWMutex
    path string
}

func New(path string) (*CSVStore, error)   // os.MkdirAll for the dir, create file+header if absent
func (s *CSVStore) Create(t task.Task) error
func (s *CSVStore) Get(issueID string) (task.Task, error)
func (s *CSVStore) List() ([]task.Task, error)
func (s *CSVStore) Update(issueID string, fn store.UpdateFunc) (task.Task, error)

// unexported, no locking themselves — callers hold the lock
func (s *CSVStore) readAll() ([]task.Task, error)
func (s *CSVStore) writeAll(tasks []task.Task) error
```

**CSV columns** (header + one row per task):
```
issue_id,issue_type,title,status,pr_links,date_of_log_creation,date_of_completion
ISSUE-1,Story,Add login page,inWork,,2026-08-07T10:15:00Z,
ISSUE-2,Defect,Fix crash on save,completed,https://github.com/org/repo/pull/12;https://github.com/org/repo/pull/15,2026-08-06T09:00:00Z,2026-08-07T11:30:00Z
```
- Multiple PR links are joined into the single `pr_links` cell with a `;` separator (split/join on read/write) — simpler to eyeball in a raw CSV than relying on `encoding/csv`'s automatic quoting of embedded commas, and avoids ambiguity if a URL ever contains a comma itself.
- Timestamps stored as `time.RFC3339`, UTC. Empty string when `DateOfCompletion` is nil.
- Use `encoding/csv` (`csv.NewReader`/`csv.NewWriter`), never manual `strings.Split(",")` — teaching point: naive splitting breaks the moment any field contains a comma or embedded newline; `encoding/csv` handles RFC 4180 quoting/escaping correctly.

**Locking strategy**: one `sync.RWMutex` on `CSVStore`. `Get`/`List` take `RLock` (concurrent reads allowed); `Create`/`Update` take the exclusive `Lock` (both need a consistent whole-file read before writing back). Always `defer s.mu.Unlock()` immediately after acquiring, so the lock releases even on a panic.

Comment explicitly on **why pointer receivers are mandatory**: `CSVStore` embeds a `sync.RWMutex` by value; a value-receiver method would copy the whole struct — including the mutex — into the call, silently locking a copy instead of the real one. Rule of thumb: once a type has a mutex (or any field where copying is wrong), every method takes a pointer receiver and the type is only ever used via `*CSVStore`.

**Atomic write** (`writeAll`):
1. `os.CreateTemp(filepath.Dir(s.path), "tasks-*.tmp")` — must be in the *same directory* as the target file, because `os.Rename` is only atomic within the same filesystem/volume; a temp file under `os.TempDir()` could land on a different drive on Windows, silently turning "atomic rename" into copy+delete.
2. Write header + rows via `csv.Writer`, `Flush()`, check `Writer.Error()`, `f.Close()`.
3. `os.Rename(tmpPath, s.path)` — atomic on NTFS/POSIX: readers see either the fully-old or fully-new file, never a half-written one, even across a crash.
4. `defer os.Remove(tmpPath)` guarded by a `renamed bool` flag, so a leftover temp file is cleaned up on any error path but not double-removed after a successful rename.

Call this function out as the teaching centerpiece for "why CSV isn't a database": every write rewrites the *entire* file because CSV has no row-level update primitive — fine at small scale, and exactly why `Store` is an interface (swapping in SQLite/Postgres later touches only `csvstore`, not `service` or `httpapi`).

`Update`'s implementation: read all rows, find the index by `IssueID` (else `store.ErrNotFound`), copy that element into a local `task.Task`, call `fn(&copy)`, and only on `fn`'s success write the mutated copy back into the slice and persist — so a validation failure inside `fn` never touches the in-memory slice or disk.

## Service Layer — `internal/service/service.go`

```go
type TaskService struct {
    store store.Store
}
func New(s store.Store) *TaskService

func (svc *TaskService) CreateTask(issueID string, issueType task.IssueType, title string) (task.Task, error)
func (svc *TaskService) GetTask(issueID string) (task.Task, error)
func (svc *TaskService) ListTasks() ([]task.Task, error)
func (svc *TaskService) UpdateStatus(issueID string, newStatus task.Status) (task.Task, error)
func (svc *TaskService) UpdateTitle(issueID string, title string) (task.Task, error)
func (svc *TaskService) UpdateIssueType(issueID string, issueType task.IssueType) (task.Task, error)
func (svc *TaskService) AddPRLink(issueID string, link string) (task.Task, error)
```

Business rules that live here (not in the store, not in the handler):
- `CreateTask`: `issueID`/`title` non-empty, `issueType.Valid()`; defaults `Status = task.StatusInWork` and stamps `DateOfLogCreation = time.Now().UTC()`.
- `UpdateStatus`: validates `newStatus.Valid()` (else wraps `task.ErrInvalidStatus`); inside the `store.UpdateFunc` closure, sets `t.Status = newStatus` and, only when `newStatus == task.StatusCompleted`, stamps `t.DateOfCompletion = &now`. Default behavior: never *unset* `DateOfCompletion` if status later moves away from completed — treated as a historical fact, not a live flag. (Flag this as a product assumption worth confirming later, but reasonable default.)
- `UpdateTitle`: non-empty check, else `task.ErrInvalidTitle`.
- `UpdateIssueType`: `issueType.Valid()` check, else `task.ErrInvalidIssueType`.
- `AddPRLink`: validates the link with `net/url.ParseRequestURI` (else `task.ErrInvalidPRLink`), then appends to `t.PRLinks` inside the update closure — a good, low-cost teaching moment for `net/url`.
- All timestamps `time.Now().UTC()`, never local time — store/transmit in UTC, let the frontend localize; avoids DST/timezone ambiguity.
- Every returned error wrapped with context, e.g. `fmt.Errorf("service: update status for %q: %w", issueID, err)` — preserves the sentinel underneath so the handler's `errors.Is` checks still work through the chain.

What does **not** live here: no HTTP concepts (status codes, JSON), no CSV/file concepts — `service` only ever talks to the `store.Store` interface.

## HTTP Layer — `internal/httpapi/`

### Routing table (`router.go`)

| Method | Path                          | Handler          | Purpose                              |
|--------|-------------------------------|-------------------|----------------------------------------|
| POST   | `/tasks`                      | `CreateTask`      | create a new task log                  |
| GET    | `/tasks`                      | `ListTasks`       | list all tasks (for the future UI)     |
| GET    | `/tasks/{issueId}`            | `GetTask`         | fetch one task                         |
| PATCH  | `/tasks/{issueId}/status`     | `UpdateStatus`    | change status (stamps completion)      |
| PATCH  | `/tasks/{issueId}/title`      | `UpdateTitle`     | change title                           |
| PATCH  | `/tasks/{issueId}/type`       | `UpdateIssueType` | change issue type                      |
| POST   | `/tasks/{issueId}/pr-links`   | `AddPRLink`       | append one PR link                     |

```go
mux.HandleFunc("POST /tasks", h.CreateTask)
mux.HandleFunc("GET /tasks", h.ListTasks)
mux.HandleFunc("GET /tasks/{issueId}", h.GetTask)
mux.HandleFunc("PATCH /tasks/{issueId}/status", h.UpdateStatus)
mux.HandleFunc("PATCH /tasks/{issueId}/title", h.UpdateTitle)
mux.HandleFunc("PATCH /tasks/{issueId}/type", h.UpdateIssueType)
mux.HandleFunc("POST /tasks/{issueId}/pr-links", h.AddPRLink)
```
Teaching point: the `"METHOD /path/{param}"` pattern syntax is new as of Go 1.22 (`r.PathValue("issueId")` reads the wildcard) — before that, routers like gorilla/mux or chi existed specifically to fill this gap. PATCH (not PUT) is used for the three field-update endpoints because PUT implies whole-resource replacement while PATCH implies a partial update; POST is used for `/pr-links` because appending to a collection is a creation, not an idempotent update.

### DTOs (`dto.go`)

```go
type CreateTaskRequest struct {
    IssueID   string        `json:"issueId"`
    IssueType task.IssueType `json:"issueType"`
    Title     string        `json:"title"`
}
type UpdateStatusRequest struct { Status task.Status `json:"status"` }
type UpdateTitleRequest struct { Title string `json:"title"` }
type UpdateIssueTypeRequest struct { IssueType task.IssueType `json:"issueType"` }
type AddPRLinkRequest struct { PRLink string `json:"prLink"` }
type ErrorResponse struct { Error string `json:"error"` }
```
Responses reuse `task.Task` directly (its tags already define the wire shape) — simplest option at this size; a larger API would split public response DTOs from the internal domain model, but that's premature here.

### Handlers (`handlers.go`)

```go
type Handlers struct { svc *service.TaskService }
func NewHandlers(svc *service.TaskService) *Handlers

func (h *Handlers) CreateTask(w http.ResponseWriter, r *http.Request)     // decode, svc.CreateTask, 201
func (h *Handlers) ListTasks(w http.ResponseWriter, r *http.Request)      // 200 + []task.Task
func (h *Handlers) GetTask(w http.ResponseWriter, r *http.Request)        // PathValue, 200/404
func (h *Handlers) UpdateStatus(w http.ResponseWriter, r *http.Request)   // 200/400/404
func (h *Handlers) UpdateTitle(w http.ResponseWriter, r *http.Request)    // 200/400/404
func (h *Handlers) UpdateIssueType(w http.ResponseWriter, r *http.Request)// 200/400/404
func (h *Handlers) AddPRLink(w http.ResponseWriter, r *http.Request)      // 200/400/404

func writeJSON(w http.ResponseWriter, status int, v any)
func writeError(w http.ResponseWriter, err error)   // central error-to-status mapping
```

**Error-to-status mapping**, one function used by every handler:
```go
switch {
case errors.Is(err, store.ErrNotFound):      // 404
case errors.Is(err, store.ErrAlreadyExists): // 409
case errors.Is(err, task.ErrInvalidStatus),
     errors.Is(err, task.ErrInvalidIssueType),
     errors.Is(err, task.ErrInvalidTitle),
     errors.Is(err, task.ErrInvalidPRLink):   // 400
default:                                       // 500, log server-side, don't leak details to client
}
```
`errors.Is` walks the `%w` chain, so this works even though `service` wraps sentinels with extra context. Also cover in comments: set `Content-Type: application/json` before `WriteHeader`; decode bodies with `json.NewDecoder(r.Body).Decode(&req)`, 400 on decode failure; no need to manually close `r.Body` (the server does it) — a common beginner question.

## `cmd/server/main.go` — wiring

```go
func main() {
    dataPath := flag.String("data", "data/tasks.csv", "path to CSV data file")
    addr := flag.String("addr", ":8080", "HTTP listen address")
    flag.Parse()

    st, err := csvstore.New(*dataPath)
    if err != nil { log.Fatalf("init store: %v", err) }

    svc := service.New(st)
    handlers := httpapi.NewHandlers(svc)
    mux := httpapi.NewRouter(handlers)

    srv := &http.Server{
        Addr:              *addr,
        Handler:           mux,
        ReadHeaderTimeout: 5 * time.Second,
    }
    log.Printf("listening on %s (data file: %s)", *addr, *dataPath)
    if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
        log.Fatalf("server error: %v", err)
    }
}
```
Wiring order is strictly bottom-up: **store → service → handlers → mux → server**. Teaching points: `flag` for simple CLI config; building `http.Server` explicitly (not bare `http.ListenAndServe`) so `ReadHeaderTimeout` can be set — a known Go robustness gotcha (slowloris-style attacks) worth flagging even here; graceful shutdown (`signal.NotifyContext` + `srv.Shutdown`) is mentioned as a natural next step rather than built now, to keep scope tight.

## Testing Strategy

- **`internal/store/csvstore/csvstore_test.go`**: `t.TempDir()` per test for a fresh CSV file (auto-cleaned). Cover: create+get round-trip (including `PRLinks` and `IssueType`); duplicate create → `ErrAlreadyExists`; get/update missing → `ErrNotFound`; a concurrency test firing many goroutines through `Create`/`Update` via `sync.WaitGroup`, run with `go test -race`.
- **`internal/service/service_test.go`**: table-driven tests, especially `UpdateStatus` (valid vs. invalid, asserting `DateOfCompletion` nil→non-nil on transition to completed) and `AddPRLink` (valid/invalid URL, list grows). Use a small in-package fake implementing `store.Store` (in-memory map) rather than the real CSV store — demonstrates interfaces enabling test doubles, and keeps tests fast/hermetic.
- **`internal/httpapi/handlers_test.go`**: `httptest.NewRequest` + `httptest.NewRecorder` against the fake store + real service; assert status codes and JSON bodies for a couple of happy paths plus not-found/invalid-input error paths.
- Run throughout: `go vet ./...` and `go test ./... -race`.

## Teaching-Moment Checklist (comment explicitly on these in code)

1. Interfaces for dependency inversion (`store.Store` lets `service`/`httpapi` be tested without knowing CSV exists).
2. Pointer vs. value receivers — mandatory on `*CSVStore` because it embeds a mutex.
3. `sync.RWMutex` — shared `RLock` reads vs. exclusive `Lock` writes, always paired with `defer Unlock()`.
4. Sentinel errors + `fmt.Errorf("...: %w", err)` + `errors.Is`.
5. `*time.Time` as the nullable-timestamp idiom, paired with `json:"...,omitempty"`.
6. `[]string` as the natural "optional list" idiom (no pointer needed, unlike a scalar).
7. Struct tags for JSON field naming.
8. Atomic file writes: temp file in the *same directory* + `os.Rename`, and why the ordering/location matters.
9. `encoding/csv` vs. naive string splitting.
10. Go 1.22+ `ServeMux` method+pattern routing and `r.PathValue`.
11. Closures/higher-order functions — `store.UpdateFunc` avoiding a Get-then-Save race, and how it backs multiple different service operations.
12. Table-driven tests with `t.Run` subtests.
13. `t.TempDir()` for hermetic filesystem tests, `go test -race`.
14. Returning copies (not internal slice/pointer aliases) from `Get`/`List` so callers can't mutate store-internal state.
15. Explicit `http.Server` struct (timeouts) vs. bare `http.ListenAndServe`.

## Verification

1. `go build ./...` — confirms everything compiles.
2. `go vet ./...` and `go test ./... -race` — static checks + tests including the concurrency race detector.
3. Run the server (`go run ./cmd/server`) and exercise the API with `curl`:
   - `curl -X POST localhost:8080/tasks -d '{"issueId":"ISSUE-1","issueType":"Story","title":"Add login page"}'`
   - `curl localhost:8080/tasks` and `curl localhost:8080/tasks/ISSUE-1`
   - `curl -X PATCH localhost:8080/tasks/ISSUE-1/status -d '{"status":"completed"}'`
   - `curl -X POST localhost:8080/tasks/ISSUE-1/pr-links -d '{"prLink":"https://github.com/org/repo/pull/1"}'`
   - Inspect `data/tasks.csv` directly to confirm rows/columns look right after each step.
4. Confirm error paths: creating a duplicate `issueId` → 409; invalid `status`/`issueType` value → 400; unknown `issueId` → 404.

### Critical Files
- `internal/task/task.go`, `internal/task/errors.go`
- `internal/store/store.go`
- `internal/store/csvstore/csvstore.go`
- `internal/service/service.go`
- `internal/httpapi/dto.go`, `internal/httpapi/handlers.go`, `internal/httpapi/router.go`
- `cmd/server/main.go`
