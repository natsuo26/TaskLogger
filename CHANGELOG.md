# Changelog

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
