package csvstore

import (
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"example.com/taskLoggerService/internal/store"
	"example.com/taskLoggerService/internal/task"
)

// newTestStore builds a CSVStore backed by a fresh file inside t.TempDir().
// t.TempDir() creates a directory unique to this test and registers it for
// automatic removal when the test finishes — no manual cleanup code needed,
// and no risk of one test's data file colliding with another's.
func newTestStore(t *testing.T) *CSVStore {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tasks.csv")
	s, err := New(path)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

func TestCreateAndGet(t *testing.T) {
	s := newTestStore(t)
	in := task.Task{
		IssueID:           "ISSUE-1",
		IssueType:         task.IssueTypeStory,
		Title:             "Add login page",
		Status:            task.StatusInWork,
		DateOfLogCreation: time.Now().UTC().Truncate(time.Second),
	}
	if err := s.Create(in); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := s.Get("ISSUE-1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.IssueID != in.IssueID || got.Title != in.Title || got.IssueType != in.IssueType || got.Status != in.Status {
		t.Fatalf("got %+v, want %+v", got, in)
	}
	if !got.DateOfLogCreation.Equal(in.DateOfLogCreation) {
		t.Fatalf("DateOfLogCreation = %v, want %v", got.DateOfLogCreation, in.DateOfLogCreation)
	}
}

func TestCreateDuplicate(t *testing.T) {
	s := newTestStore(t)
	in := task.Task{IssueID: "ISSUE-1", IssueType: task.IssueTypeStory, Title: "x", Status: task.StatusInWork, DateOfLogCreation: time.Now().UTC()}
	if err := s.Create(in); err != nil {
		t.Fatalf("Create: %v", err)
	}

	err := s.Create(in)
	if !errors.Is(err, store.ErrAlreadyExists) {
		t.Fatalf("Create duplicate: got %v, want ErrAlreadyExists", err)
	}
}

func TestGetMissing(t *testing.T) {
	s := newTestStore(t)
	_, err := s.Get("nope")
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("Get missing: got %v, want ErrNotFound", err)
	}
}

func TestUpdateMissing(t *testing.T) {
	s := newTestStore(t)
	_, err := s.Update("nope", func(t *task.Task) error { return nil })
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("Update missing: got %v, want ErrNotFound", err)
	}
}

func TestUpdatePRLinksAndIssueType(t *testing.T) {
	s := newTestStore(t)
	in := task.Task{IssueID: "ISSUE-1", IssueType: task.IssueTypeStory, Title: "x", Status: task.StatusInWork, DateOfLogCreation: time.Now().UTC()}
	if err := s.Create(in); err != nil {
		t.Fatalf("Create: %v", err)
	}

	updated, err := s.Update("ISSUE-1", func(t *task.Task) error {
		t.PRLinks = append(t.PRLinks, "https://example.com/pr/1")
		t.IssueType = task.IssueTypeDefect
		return nil
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if len(updated.PRLinks) != 1 || updated.PRLinks[0] != "https://example.com/pr/1" {
		t.Fatalf("PRLinks = %v", updated.PRLinks)
	}
	if updated.IssueType != task.IssueTypeDefect {
		t.Fatalf("IssueType = %v", updated.IssueType)
	}

	// Round-trip through disk: read it back with a fresh Get to make sure
	// writeAll actually persisted the change, not just the in-memory copy
	// Update happened to return.
	got, err := s.Get("ISSUE-1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(got.PRLinks) != 1 {
		t.Fatalf("persisted PRLinks = %v", got.PRLinks)
	}
}

func TestListEmpty(t *testing.T) {
	s := newTestStore(t)
	tasks, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("List = %v, want empty", tasks)
	}
}

// TestConcurrentCreateAndUpdate exercises CSVStore from many goroutines at
// once. Run with `go test -race`: if CSVStore's locking were wrong (e.g. a
// missing lock, or a value receiver copying the mutex), this is the kind of
// test that would catch it.
func TestConcurrentCreateAndUpdate(t *testing.T) {
	s := newTestStore(t)
	const n = 20

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("ISSUE-%d", i)
			if err := s.Create(task.Task{
				IssueID: id, IssueType: task.IssueTypeStory, Title: "x",
				Status: task.StatusInWork, DateOfLogCreation: time.Now().UTC(),
			}); err != nil {
				t.Errorf("Create %s: %v", id, err)
			}
		}(i)
	}
	wg.Wait()

	tasks, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(tasks) != n {
		t.Fatalf("List returned %d tasks, want %d", len(tasks), n)
	}

	var wg2 sync.WaitGroup
	for i := 0; i < n; i++ {
		wg2.Add(1)
		go func(i int) {
			defer wg2.Done()
			id := fmt.Sprintf("ISSUE-%d", i)
			if _, err := s.Update(id, func(t *task.Task) error {
				t.PRLinks = append(t.PRLinks, "https://example.com/pr/1")
				return nil
			}); err != nil {
				t.Errorf("Update %s: %v", id, err)
			}
		}(i)
	}
	wg2.Wait()
}
