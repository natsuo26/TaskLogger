# How This Service Is Put Together

A guide to reading this codebase for the first time, and to how a single
request actually flows through it. Read [go.mod](go.mod) first (module name,
Go version), then come back here.

## 1. The shape of it

Four layers, each only aware of the one directly below it:

```
cmd/server/main.go        (wires everything together, starts listening)
        │
        ▼
internal/httpapi/         (HTTP: routing, JSON in/out, status codes)
        │  talks to *service.TaskService
        ▼
internal/service/         (business rules: validation, defaults, timestamps)
        │  talks to the store.Store INTERFACE, not csvstore directly
        ▼
internal/store/            → internal/store/csvstore/
   (Store interface,          (the only implementation today:
    sentinel errors)           reads/writes internal/task.Task as CSV rows)
        │
        ▼
internal/task/            (the Task struct, Status/IssueType enums — no
                            behavior, just the shared vocabulary every
                            other layer imports)
```

Why layered like this: `service` never imports `csvstore` or `net/http`,
and `httpapi` never imports `csvstore` either — both only know about the
`store.Store` interface / `*service.TaskService`. That's what let the tests
in `csvstore_test.go`, `service_test.go`, and `handlers_test.go` swap in
fakes or temp files instead of needing a shared real database. See
[internal/store/store.go](internal/store/store.go) for the interface that
makes this possible.

## 2. Suggested reading order

Each file's comments explain a specific Go idiom in depth — this order
introduces concepts roughly least-to-most-complex:

1. [internal/task/task.go](internal/task/task.go) — the `Task` struct,
   `Status`/`IssueType` enums (typed strings), why `DateOfCompletion` is a
   `*time.Time`.
2. [internal/task/errors.go](internal/task/errors.go) — sentinel errors,
   the `errors.Is` / `%w` pattern used everywhere from here on.
3. [internal/store/store.go](internal/store/store.go) — the `Store`
   interface, and why `Update` takes a callback instead of a plain
   get/save pair.
4. [internal/store/csvstore/csvstore.go](internal/store/csvstore/csvstore.go)
   — the only "hard" file: mutex locking, atomic temp-file+rename writes,
   CSV column format. Worth reading slowly.
5. [internal/service/service.go](internal/service/service.go) — where
   validation and timestamp rules actually live.
6. [internal/httpapi/dto.go](internal/httpapi/dto.go),
   [handlers.go](internal/httpapi/handlers.go),
   [router.go](internal/httpapi/router.go) — request/response shapes,
   error-to-HTTP-status mapping, the route table.
7. [cmd/server/main.go](cmd/server/main.go) — the composition root, ties
   every layer above into one running program.

## 3. Tracing a request end-to-end

### Example A — `POST /tasks` (create)

| Step | File : line |
|---|---|
| 1. Server receives the request, `ServeMux` matches `POST /tasks` | [router.go:22](internal/httpapi/router.go#L22) |
| 2. Handler decodes the JSON body into a `CreateTaskRequest` | [handlers.go:26](internal/httpapi/handlers.go#L26), request shape at [dto.go:11](internal/httpapi/dto.go#L11) |
| 3. Handler calls `svc.CreateTask(...)` | [handlers.go:33](internal/httpapi/handlers.go#L33) |
| 4. Service validates `issueID`/`title` non-empty and `issueType.Valid()`, defaults `Status = StatusInWork`, stamps `DateOfLogCreation` | [service.go:33](internal/service/service.go#L33) |
| 5. Service calls `store.Create(t)` | [service.go:56](internal/service/service.go#L56) |
| 6. CSVStore takes the write lock, reads the whole file, checks for a duplicate `IssueID`, appends, writes the whole file back atomically | [csvstore.go:86](internal/store/csvstore/csvstore.go#L86) → [writeAll at csvstore.go:214](internal/store/csvstore/csvstore.go#L214) |
| 7. Success bubbles back up unchanged; handler writes `201` + the created `Task` as JSON | [handlers.go:38](internal/httpapi/handlers.go#L38) |

**Error path**: if the `IssueID` already exists, step 6 returns
`store.ErrAlreadyExists` (defined in
[store.go:20](internal/store/store.go#L20)). The service wraps it with
context (`fmt.Errorf("...: %w", err)`) and returns it unchanged in shape.
The handler's `writeError` at
[handlers.go:155](internal/httpapi/handlers.go#L155) uses `errors.Is` to
recognize the wrapped sentinel and responds `409 Conflict` — even though
the concrete error string has three layers of wrapping around it by the
time it gets there.

### Example B — `PATCH /tasks/{issueId}/status` (the interesting one: completion stamping)

| Step | File : line |
|---|---|
| 1. Route match, `{issueId}` captured as a path wildcard | [router.go:23](internal/httpapi/router.go#L23) |
| 2. Handler reads `r.PathValue("issueId")`, decodes `{"status": "..."}` | [handlers.go:70](internal/httpapi/handlers.go#L70) |
| 3. Service checks `newStatus.Valid()` | [service.go:85](internal/service/service.go#L85) |
| 4. Service calls `store.Update(issueID, fn)`, where `fn` is a **closure** that sets `t.Status` and — only if transitioning to `completed` — stamps `t.DateOfCompletion = &now` | [service.go:89](internal/service/service.go#L89) |
| 5. CSVStore's `Update` takes the write lock, finds the row, hands a *copy* of it to `fn`, and only persists if `fn` returns `nil` | [csvstore.go:135](internal/store/csvstore/csvstore.go#L135) |
| 6. Handler returns `200` + the updated `Task` | [handlers.go:81](internal/httpapi/handlers.go#L81) |

This closure-based `Update` is the one mechanism behind **all four**
patchable fields (status, title, issue type, PR links) — compare
[service.go:105](internal/service/service.go#L105) (title),
[service.go:122](internal/service/service.go#L122) (issue type), and
[service.go:142](internal/service/service.go#L142) (PR links): same
`store.Update(issueID, func(t *task.Task) error { ... })` shape every time,
just a different mutation inside the closure.

## 4. The route table

| Method | Path | Handler | Service call |
|---|---|---|---|
| `POST` | `/tasks` | `CreateTask` | `svc.CreateTask` |
| `GET` | `/tasks` | `ListTasks` | `svc.ListTasks` |
| `GET` | `/tasks/{issueId}` | `GetTask` | `svc.GetTask` |
| `PATCH` | `/tasks/{issueId}/status` | `UpdateStatus` | `svc.UpdateStatus` |
| `PATCH` | `/tasks/{issueId}/title` | `UpdateTitle` | `svc.UpdateTitle` |
| `PATCH` | `/tasks/{issueId}/type` | `UpdateIssueType` | `svc.UpdateIssueType` |
| `POST` | `/tasks/{issueId}/pr-links` | `AddPRLink` | `svc.AddPRLink` |

Full table wired in [router.go](internal/httpapi/router.go).

## 5. Where errors come from, and where they're turned into HTTP status codes

All errors funnel through one function,
[`writeError` in handlers.go:155](internal/httpapi/handlers.go#L155):

| Sentinel | Defined in | HTTP status |
|---|---|---|
| `store.ErrNotFound` | [store.go:19](internal/store/store.go#L19) | 404 |
| `store.ErrAlreadyExists` | [store.go:20](internal/store/store.go#L20) | 409 |
| `task.ErrInvalidStatus` / `ErrInvalidIssueType` / `ErrInvalidTitle` / `ErrInvalidPRLink` | [errors.go](internal/task/errors.go) | 400 |
| anything else | — | 500 (logged server-side, generic message to the client) |

Every layer between where a sentinel is created and where it's checked
wraps it with `fmt.Errorf("context: %w", err)` rather than creating a new
error — that's *why* `errors.Is` still works at the handler even though the
error text has accumulated several layers of context by then.

## 6. The CSV file itself

Location: `data/tasks.csv` by default (`-data` flag on
[main.go](cmd/server/main.go) to change it). Columns, defined in
[csvstore.go:23](internal/store/csvstore/csvstore.go#L23):

```
issue_id,issue_type,title,status,pr_links,date_of_log_creation,date_of_completion
```

- `pr_links` holds multiple URLs joined with `;`.
- Timestamps are RFC3339, UTC.
- `date_of_completion` is an empty cell until the task is completed.

Every write rewrites the *entire* file (temp file + atomic rename — see
[csvstore.go:214](internal/store/csvstore/csvstore.go#L214)). That's a
scale limit worth knowing about, and exactly why `store.Store` is an
interface: swapping in a real database later is a new file implementing
that interface, not a rewrite of `service` or `httpapi`.

## 7. If you want to add something

- **A new field on Task**: add it to the struct in
  [task.go](internal/task/task.go), add a column to `csvHeader` /
  `taskToRecord` / `recordToTask` in
  [csvstore.go](internal/store/csvstore/csvstore.go), decide whether it's
  set on create ([service.go:33](internal/service/service.go#L33)) and/or
  needs its own update method + endpoint (follow the `UpdateTitle` pattern
  through service → dto → handler → router).
- **A new endpoint**: add a method to `Handlers` in
  [handlers.go](internal/httpapi/handlers.go), register it in
  [router.go](internal/httpapi/router.go), add a request struct to
  [dto.go](internal/httpapi/dto.go) if it takes a body.
- **A new validation rule**: it belongs in
  [service.go](internal/service/service.go), not in `csvstore` or
  `handlers` — see §"What does NOT live here" in the comments at the
  bottom of that file's doc comment.

## 8. Running and testing

```
go run ./cmd/server                # starts on :8080, data/tasks.csv
go build ./...                     # compile everything
go vet ./...                       # static checks
go test ./...                      # unit + integration tests
go test ./... -race                # same, with the data-race detector
                                    # (needs a C compiler / CGO_ENABLED=1)
```

Tests, in the same dependency order as the code itself:
[csvstore_test.go](internal/store/csvstore/csvstore_test.go) →
[service_test.go](internal/service/service_test.go) →
[handlers_test.go](internal/httpapi/handlers_test.go).
