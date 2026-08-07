// Package service holds the business rules for tasks: validation, default
// values, and timestamp-stamping. It knows nothing about HTTP (status
// codes, JSON) or CSV (files, locking) — it only ever talks to the
// store.Store interface, which is what lets it be unit-tested against an
// in-memory fake instead of a real file.
package service

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"example.com/taskLoggerService/internal/store"
	"example.com/taskLoggerService/internal/task"
)

// TaskService implements the task-related use cases on top of a Store.
type TaskService struct {
	store store.Store
}

// New builds a TaskService backed by s. Taking a store.Store interface
// (not *csvstore.CSVStore) here is what decouples this package from CSV
// entirely — any type satisfying store.Store works, including test fakes.
func New(s store.Store) *TaskService {
	return &TaskService{store: s}
}

// CreateTask creates a new task log. Status always starts at StatusInWork
// and DateOfLogCreation is always stamped server-side — callers cannot
// override either.
func (svc *TaskService) CreateTask(issueID string, issueType task.IssueType, title string) (task.Task, error) {
	issueID = strings.TrimSpace(issueID)
	title = strings.TrimSpace(title)

	if issueID == "" {
		return task.Task{}, fmt.Errorf("service: create task: issue id: %w", task.ErrInvalidTitle)
	}
	if !issueType.Valid() {
		return task.Task{}, fmt.Errorf("service: create task %q: %w", issueID, task.ErrInvalidIssueType)
	}
	if title == "" {
		return task.Task{}, fmt.Errorf("service: create task %q: %w", issueID, task.ErrInvalidTitle)
	}

	t := task.Task{
		IssueID:           issueID,
		IssueType:         issueType,
		Title:             title,
		Status:            task.StatusInWork,
		DateOfLogCreation: time.Now().UTC(),
	}

	if err := svc.store.Create(t); err != nil {
		return task.Task{}, fmt.Errorf("service: create task %q: %w", issueID, err)
	}
	return t, nil
}

// GetTask returns a single task by IssueID.
func (svc *TaskService) GetTask(issueID string) (task.Task, error) {
	t, err := svc.store.Get(issueID)
	if err != nil {
		return task.Task{}, fmt.Errorf("service: get task %q: %w", issueID, err)
	}
	return t, nil
}

// ListTasks returns every task.
func (svc *TaskService) ListTasks() ([]task.Task, error) {
	tasks, err := svc.store.List()
	if err != nil {
		return nil, fmt.Errorf("service: list tasks: %w", err)
	}
	return tasks, nil
}

// UpdateStatus changes a task's status. Transitioning to StatusCompleted
// stamps DateOfCompletion; moving away from StatusCompleted later does NOT
// clear it again — DateOfCompletion is treated as a historical fact ("the
// task was completed at time X"), not a live flag that tracks current
// status. That's a reasonable default for a first version; revisit if the
// product needs "un-completing" to actually erase the record.
func (svc *TaskService) UpdateStatus(issueID string, newStatus task.Status) (task.Task, error) {
	if !newStatus.Valid() {
		return task.Task{}, fmt.Errorf("service: update status for %q: %w", issueID, task.ErrInvalidStatus)
	}

	updated, err := svc.store.Update(issueID, func(t *task.Task) error {
		t.Status = newStatus
		if newStatus == task.StatusCompleted && t.DateOfCompletion == nil {
			now := time.Now().UTC()
			t.DateOfCompletion = &now
		}
		return nil
	})
	if err != nil {
		return task.Task{}, fmt.Errorf("service: update status for %q: %w", issueID, err)
	}
	return updated, nil
}

// UpdateTitle changes a task's title.
func (svc *TaskService) UpdateTitle(issueID, title string) (task.Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return task.Task{}, fmt.Errorf("service: update title for %q: %w", issueID, task.ErrInvalidTitle)
	}

	updated, err := svc.store.Update(issueID, func(t *task.Task) error {
		t.Title = title
		return nil
	})
	if err != nil {
		return task.Task{}, fmt.Errorf("service: update title for %q: %w", issueID, err)
	}
	return updated, nil
}

// UpdateIssueType changes a task's issue type.
func (svc *TaskService) UpdateIssueType(issueID string, issueType task.IssueType) (task.Task, error) {
	if !issueType.Valid() {
		return task.Task{}, fmt.Errorf("service: update issue type for %q: %w", issueID, task.ErrInvalidIssueType)
	}

	updated, err := svc.store.Update(issueID, func(t *task.Task) error {
		t.IssueType = issueType
		return nil
	})
	if err != nil {
		return task.Task{}, fmt.Errorf("service: update issue type for %q: %w", issueID, err)
	}
	return updated, nil
}

// AddPRLink appends one PR link to a task's PRLinks list. Validating with
// url.ParseRequestURI (rather than url.Parse) is deliberate: Parse accepts
// almost anything, including a bare relative string like "hello", while
// ParseRequestURI requires an absolute URL — a much better fit for "this
// must actually be a usable link".
func (svc *TaskService) AddPRLink(issueID, link string) (task.Task, error) {
	link = strings.TrimSpace(link)
	if link == "" {
		return task.Task{}, fmt.Errorf("service: add PR link for %q: %w", issueID, task.ErrInvalidPRLink)
	}
	if _, err := url.ParseRequestURI(link); err != nil {
		return task.Task{}, fmt.Errorf("service: add PR link for %q: %w", issueID, task.ErrInvalidPRLink)
	}

	updated, err := svc.store.Update(issueID, func(t *task.Task) error {
		t.PRLinks = append(t.PRLinks, link)
		return nil
	})
	if err != nil {
		return task.Task{}, fmt.Errorf("service: add PR link for %q: %w", issueID, err)
	}
	return updated, nil
}
