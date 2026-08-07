// Package task defines the core domain model for this service: a Task,
// its Status, and its IssueType. Nothing in this package knows about HTTP,
// JSON transport, or CSV files — it's pure domain logic, which is what lets
// the store/service/httpapi layers all depend on it without depending on
// each other.
package task

import "time"

// Status is a "typed string" — an enum, Go-style.
//
// Go has no built-in enum keyword. The idiomatic substitute is a defined
// type (`type Status string`) plus a fixed set of exported constants of
// that type. Compare this to just using a bare `string` field on Task:
// with a defined type, the compiler stops you from accidentally passing an
// arbitrary string where a Status is expected, while JSON/CSV encoding
// still just sees a plain, human-readable string like "inWork". Contrast
// this with C-style enums backed by `int` + `iota`: those are more compact,
// but unreadable on the wire ("2" means nothing without the source code),
// so for a field that gets serialized to JSON/CSV, a string-backed type is
// the better trade-off.
type Status string

const (
	StatusInWork    Status = "inWork"
	StatusImpeded   Status = "impeded"
	StatusRejected  Status = "rejected"
	StatusTesting   Status = "testing"
	StatusCompleted Status = "completed"
)

// Valid reports whether s is one of the known Status constants. This is the
// single place membership in the "enum" is checked — callers (the service
// layer) call this instead of re-deriving the list of valid values.
func (s Status) Valid() bool {
	switch s {
	case StatusInWork, StatusImpeded, StatusRejected, StatusTesting, StatusCompleted:
		return true
	default:
		return false
	}
}

// IssueType classifies what kind of work a Task represents. Same "typed
// string enum" idiom as Status above.
type IssueType string

const (
	IssueTypeDefect      IssueType = "Defect"
	IssueTypeMaintenance IssueType = "Maintenance"
	IssueTypeAction      IssueType = "Action"
	IssueTypeStory       IssueType = "Story"
	IssueTypeSpike       IssueType = "Spike"
)

func (t IssueType) Valid() bool {
	switch t {
	case IssueTypeDefect, IssueTypeMaintenance, IssueTypeAction, IssueTypeStory, IssueTypeSpike:
		return true
	default:
		return false
	}
}

// Task is one logged work item. Struct tags (the `json:"..."` text after
// each field) tell encoding/json what key name to use on the wire — this
// lets Go keep its own naming convention (exported fields are PascalCase)
// while still producing the camelCase JSON a JS-based UI will expect.
type Task struct {
	// IssueID is caller-provided on creation and never changes afterward —
	// it's the task's identity/primary key.
	IssueID string `json:"issueId"`

	IssueType IssueType `json:"issueType"`
	Title     string    `json:"title"`
	Status    Status    `json:"status"`

	// PRLinks accumulates over the task's life (a task can end up with
	// several PRs). A nil/empty slice already means "no PRs yet" without
	// needing a pointer — unlike a scalar field, a slice's zero value
	// (nil) is a perfectly good "absent" value, and `omitempty` makes it
	// disappear from the JSON output rather than serializing as `null`.
	PRLinks []string `json:"prLinks,omitempty"`

	// DateOfLogCreation is stamped once, server-side, when the task is
	// created.
	DateOfLogCreation time.Time `json:"dateOfLogCreation"`

	// DateOfCompletion is nullable: unset until Status becomes
	// StatusCompleted. It's a *time.Time (pointer), not a plain time.Time,
	// specifically to represent that "unset" state. time.Time's own zero
	// value (`time.Time{}`) is itself a valid, real date (January 1, year
	// 1) — it can't double as a sentinel for "no completion date yet". A
	// nil pointer has no such ambiguity, and combined with `omitempty` it
	// serializes as an absent JSON field instead of that odd zero date.
	DateOfCompletion *time.Time `json:"dateOfCompletion,omitempty"`
}
