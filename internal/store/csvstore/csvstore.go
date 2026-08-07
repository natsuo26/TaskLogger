// Package csvstore is a CSV-file-backed implementation of store.Store.
//
// It deliberately keeps no in-memory cache: every call re-reads the whole
// file from disk and every write rewrites the whole file back out. That's
// the right trade-off for a small, learning-scale service — it keeps the
// code simple and means Get/List can never accidentally hand back a
// reference to some shared in-memory state (each call builds a brand new
// []task.Task from scratch). It would not scale to a large file or high
// request volume; that's exactly why store.Store is an interface — a
// future SQLite/Postgres-backed implementation can replace this one
// without service or httpapi changing at all.
package csvstore

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"example.com/taskLoggerService/internal/store"
	"example.com/taskLoggerService/internal/task"
)

// csvHeader is the fixed column order for the data file.
var csvHeader = []string{
	"issue_id", "issue_type", "title", "status",
	"pr_links", "date_of_log_creation", "date_of_completion",
}

// prLinkSeparator joins multiple PR links into the single "pr_links" CSV
// cell. A semicolon (rather than relying on encoding/csv's automatic
// quoting of embedded commas) keeps the raw file easy to eyeball, and
// avoids any ambiguity if a URL itself ever contained a comma.
const prLinkSeparator = ";"

// CSVStore implements store.Store on top of a single CSV file.
type CSVStore struct {
	// mu guards every read and write of the file. Get/List take a read
	// lock (RLock) so concurrent reads don't block each other; Create and
	// Update take the exclusive write lock (Lock) because both need a
	// consistent read-then-write of the whole file.
	//
	// Because CSVStore embeds a mutex, every method below must use a
	// pointer receiver (*CSVStore), never a value receiver. A value
	// receiver would copy the whole struct — mutex included — into the
	// method call, so any Lock()/Unlock() would operate on a *copy* of the
	// mutex instead of the real one, silently defeating the locking
	// entirely. Once a type has a mutex, it's a pointer-only type from
	// then on.
	mu   sync.RWMutex
	path string
}

// New opens (creating if necessary) a CSV-backed store at path. It ensures
// the containing directory exists and, if the file itself doesn't exist
// yet, writes just the header row so later reads always see a well-formed
// file.
func New(path string) (*CSVStore, error) {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("csvstore: create data dir: %w", err)
		}
	}

	s := &CSVStore{path: path}

	_, err := os.Stat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if err := s.writeAll(nil); err != nil {
			return nil, fmt.Errorf("csvstore: initialize data file: %w", err)
		}
	case err != nil:
		return nil, fmt.Errorf("csvstore: stat data file: %w", err)
	}

	return s, nil
}

// Create adds a new task. It fails with store.ErrAlreadyExists if
// t.IssueID is already present.
func (s *CSVStore) Create(t task.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tasks, err := s.readAll()
	if err != nil {
		return err
	}

	for _, existing := range tasks {
		if existing.IssueID == t.IssueID {
			return store.ErrAlreadyExists
		}
	}

	tasks = append(tasks, t)
	return s.writeAll(tasks)
}

// Get returns the task with the given IssueID, or store.ErrNotFound.
func (s *CSVStore) Get(issueID string) (task.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks, err := s.readAll()
	if err != nil {
		return task.Task{}, err
	}

	for _, t := range tasks {
		if t.IssueID == issueID {
			return t, nil
		}
	}
	return task.Task{}, store.ErrNotFound
}

// List returns every task currently stored.
func (s *CSVStore) List() ([]task.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.readAll()
}

// Update implements store.Store.Update — see the doc comment there for why
// this is callback-shaped rather than a separate Get/Save pair. Holding
// s.mu.Lock() for the whole function is what makes the read-modify-write
// atomic with respect to other goroutines calling Create/Get/List/Update.
func (s *CSVStore) Update(issueID string, fn store.UpdateFunc) (task.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tasks, err := s.readAll()
	if err != nil {
		return task.Task{}, err
	}

	idx := -1
	for i, t := range tasks {
		if t.IssueID == issueID {
			idx = i
			break
		}
	}
	if idx == -1 {
		return task.Task{}, store.ErrNotFound
	}

	// Copy the struct before handing it to fn. Note that assigning a
	// struct copies its fields, but a slice field's *header* copies while
	// the underlying backing array is still shared — so PRLinks also gets
	// cloned explicitly here. Without this, fn appending to PRLinks could,
	// depending on the slice's spare capacity, silently mutate the
	// original entry still sitting in `tasks` even though fn hasn't
	// returned successfully yet.
	updated := tasks[idx]
	if updated.PRLinks != nil {
		updated.PRLinks = append([]string(nil), updated.PRLinks...)
	}

	if err := fn(&updated); err != nil {
		// fn rejected the update (e.g. failed validation) — return its
		// error untouched and leave `tasks` (and disk) exactly as they
		// were.
		return task.Task{}, err
	}

	tasks[idx] = updated
	if err := s.writeAll(tasks); err != nil {
		return task.Task{}, err
	}
	return updated, nil
}

// readAll loads every task from disk. It performs no locking itself —
// every caller above already holds s.mu (read or write) before calling it.
func (s *CSVStore) readAll() ([]task.Task, error) {
	f, err := os.Open(s.path)
	if err != nil {
		return nil, fmt.Errorf("csvstore: open data file: %w", err)
	}
	defer f.Close()

	// encoding/csv, not strings.Split(",") — a hand-rolled split breaks
	// the moment any field contains a comma, a quote, or an embedded
	// newline. csv.Reader implements RFC 4180 quoting/escaping correctly.
	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("csvstore: read csv: %w", err)
	}
	if len(records) == 0 {
		return nil, nil
	}

	tasks := make([]task.Task, 0, len(records)-1)
	for _, rec := range records[1:] { // records[0] is the header row
		t, err := recordToTask(rec)
		if err != nil {
			return nil, fmt.Errorf("csvstore: parse row: %w", err)
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// writeAll atomically replaces the data file's contents with tasks. It
// performs no locking itself — callers hold s.mu.Lock() already.
func (s *CSVStore) writeAll(tasks []task.Task) error {
	dir := filepath.Dir(s.path)
	if dir == "" {
		dir = "."
	}

	// The temp file MUST be created in the same directory as the target
	// file. os.Rename is only atomic when source and destination are on
	// the same filesystem/volume — a temp file under os.TempDir() could
	// land on a different drive (common on Windows), which would silently
	// turn the "atomic rename" below into a copy-then-delete that can
	// leave a half-written or missing file if the process is interrupted
	// partway through.
	tmp, err := os.CreateTemp(dir, "tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("csvstore: create temp file: %w", err)
	}
	tmpPath := tmp.Name()

	renamed := false
	defer func() {
		if !renamed {
			os.Remove(tmpPath)
		}
	}()

	w := csv.NewWriter(tmp)
	if err := w.Write(csvHeader); err != nil {
		tmp.Close()
		return fmt.Errorf("csvstore: write header: %w", err)
	}
	for _, t := range tasks {
		if err := w.Write(taskToRecord(t)); err != nil {
			tmp.Close()
			return fmt.Errorf("csvstore: write row: %w", err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		tmp.Close()
		return fmt.Errorf("csvstore: flush csv writer: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("csvstore: close temp file: %w", err)
	}

	// os.Rename is atomic on both NTFS and POSIX filesystems: any other
	// process/goroutine opening s.path will see either the complete old
	// file or the complete new one, never a partially-written file, even
	// if this process crashes right after the rename starts.
	if err := os.Rename(tmpPath, s.path); err != nil {
		return fmt.Errorf("csvstore: rename temp file into place: %w", err)
	}
	renamed = true
	return nil
}

func taskToRecord(t task.Task) []string {
	completion := ""
	if t.DateOfCompletion != nil {
		completion = t.DateOfCompletion.UTC().Format(time.RFC3339)
	}
	return []string{
		t.IssueID,
		string(t.IssueType),
		t.Title,
		string(t.Status),
		strings.Join(t.PRLinks, prLinkSeparator),
		t.DateOfLogCreation.UTC().Format(time.RFC3339),
		completion,
	}
}

func recordToTask(rec []string) (task.Task, error) {
	if len(rec) != len(csvHeader) {
		return task.Task{}, fmt.Errorf("expected %d columns, got %d", len(csvHeader), len(rec))
	}

	created, err := time.Parse(time.RFC3339, rec[5])
	if err != nil {
		return task.Task{}, fmt.Errorf("parse date_of_log_creation: %w", err)
	}

	var completed *time.Time
	if rec[6] != "" {
		c, err := time.Parse(time.RFC3339, rec[6])
		if err != nil {
			return task.Task{}, fmt.Errorf("parse date_of_completion: %w", err)
		}
		completed = &c
	}

	var prLinks []string
	if rec[4] != "" {
		prLinks = strings.Split(rec[4], prLinkSeparator)
	}

	return task.Task{
		IssueID:           rec[0],
		IssueType:         task.IssueType(rec[1]),
		Title:             rec[2],
		Status:            task.Status(rec[3]),
		PRLinks:           prLinks,
		DateOfLogCreation: created,
		DateOfCompletion:  completed,
	}, nil
}
