package task

import "errors"

// Sentinel errors: package-level `error` values that callers compare
// against with errors.Is (not by matching error strings, which is brittle
// and breaks the moment the message wording changes).
//
// The service layer wraps these with extra context using
// fmt.Errorf("...: %w", err) before returning them — the %w verb keeps the
// original sentinel reachable inside the wrapped error, so a caller several
// layers away (e.g. the HTTP handler) can still do errors.Is(err,
// task.ErrInvalidStatus) and get true, even though the error it's holding
// is actually a longer wrapped chain like "service: update status for
// \"X\": task: invalid status".
var (
	ErrInvalidStatus    = errors.New("task: invalid status")
	ErrInvalidIssueType = errors.New("task: invalid issue type")
	ErrInvalidTitle     = errors.New("task: invalid title")
	ErrInvalidPRLink    = errors.New("task: invalid PR link")
)
