# Changelog

## [v0.0.2-alpha] - 2026-08-10

Adds a first Angular web UI on top of the existing Go API, plus the backend changes needed to support it.

### Added

- **Web UI** (`webapp/TaskServiceWebApp`): an Angular application with a task table, a create/edit task dialog, an app bar, and a reusable generic table component, wired to the backend through `TaskApiService`.
- **Filtering**: a generic table toolbar with per-column filtering, integrated into the task table and the shared generic-table component.
- **Theming**: `theme.service.ts` provides light/dark theme support across the UI.
- **CORS middleware** (`httpapi.CORS`): the server now sets permissive CORS headers and answers preflight `OPTIONS` requests so a browser UI on a different origin (e.g. the Angular dev server on `localhost:4200`) can call the API during local development.

### Changed

- Default HTTP listen address changed from `:8080` to `:48173`.

### Known limitations

- No authentication/authorization.
- No database — CSV storage rewrites the entire file on every write; not meant to scale past small/local usage.
- No graceful shutdown.
- No pagination on `GET /tasks` (client-side filtering only).
- No status-transition rules — any status can be set from any other.
- CORS is wide open (`Access-Control-Allow-Origin: *`), intended for local development only.

## [v0.0.1-alpha] - 2026-08-07

Initial alpha release: a small Go backend that logs work items ("tasks") to a CSV file and exposes them over a JSON HTTP API.

### Added

- Domain model: `Task` with immutable `IssueId`, `IssueType` (`Defect` / `Maintenance` / `Action` / `Story` / `Spike`), `Title`, `Status` (`inWork` / `impeded` / `rejected` / `testing` / `completed`), `PRLinks`, and automatic `DateOfLogCreation` / `DateOfCompletion` timestamps.
- API endpoints:
  - `POST /tasks` — create a new task log
  - `GET /tasks` — list all tasks
  - `GET /tasks/{issueId}` — fetch one task
  - `PATCH /tasks/{issueId}/status` — change status (auto-stamps `DateOfCompletion` on completion)
  - `PATCH /tasks/{issueId}/title` — change title
  - `PATCH /tasks/{issueId}/type` — change issue type
  - `POST /tasks/{issueId}/pr-links` — append a PR link
- Layered architecture (`task` domain → `store` interface → `csvstore` implementation → `service` business rules → `httpapi` HTTP layer), standard-library only, zero external dependencies.
- CSV-backed storage (`data/tasks.csv` by default, `-data` flag to override), safe under concurrent requests, written atomically (temp file + rename).
- `setup/` scripts to register the service as an auto-start-at-logon Windows scheduled task.
- `FLOW.md` walkthrough of the codebase for onboarding.

### Known limitations

- No authentication/authorization.
- No database — CSV storage rewrites the entire file on every write; not meant to scale past small/local usage.
- No graceful shutdown.
- No pagination/filtering on `GET /tasks`.
- No status-transition rules — any status can be set from any other.
- No UI yet — API only.
