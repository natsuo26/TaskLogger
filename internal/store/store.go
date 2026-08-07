// Package store defines the persistence contract for tasks, independent of
// any particular storage technology. csvstore (a sub-package) is the only
// implementation today, but nothing outside this package and csvstore
// needs to know that — service and httpapi only ever talk to the Store
// interface below. This is dependency inversion: the "high level" service
// layer depends on an abstraction, not on the "low level" CSV detail, so
// swapping CSV for a real database later means writing a new
// implementation of this interface without touching service or httpapi at
// all.
package store

import (
	"errors"

	"example.com/taskLoggerService/internal/task"
)

var (
	ErrNotFound      = errors.New("store: task not found")
	ErrAlreadyExists = errors.New("store: task already exists")
)

// UpdateFunc mutates a copy of the stored task in place. Returning a
// non-nil error aborts the update — nothing is persisted, and the store's
// in-memory state is left untouched.
type UpdateFunc func(t *task.Task) error

// Store is the persistence contract. All methods are safe to call from
// multiple goroutines concurrently (implementations are responsible for
// their own internal locking).
type Store interface {
	Create(t task.Task) error
	Get(issueID string) (task.Task, error)
	List() ([]task.Task, error)

	// Update looks up the task by issueID, calls fn with a pointer to a
	// *copy* of it, and — only if fn returns nil — persists the mutated
	// copy and returns it.
	//
	// This is a callback-shaped API rather than a plain "Get then Save"
	// pair on purpose. If callers instead did:
	//
	//	t, _ := store.Get(id)
	//	t.Status = newStatus
	//	store.Save(t)
	//
	// then two concurrent requests updating the same task could interleave
	// between the Get and the Save: both read the same starting state,
	// both write back their own version, and one update silently
	// disappears (a classic TOCTOU / lost-update race). By passing a
	// closure into Update, the store can hold its internal lock for the
	// *entire* read-modify-write cycle, closing that race entirely. Every
	// kind of field update (status, title, issue type, adding a PR link)
	// goes through this one method, each with a different closure.
	Update(issueID string, fn UpdateFunc) (task.Task, error)
}
