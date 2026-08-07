package service

import (
	"errors"
	"sync"
	"testing"

	"example.com/taskLoggerService/internal/store"
	"example.com/taskLoggerService/internal/task"
)

// fakeStore is a minimal in-memory implementation of store.Store used only
// in these tests. Because TaskService depends on the store.Store
// *interface* rather than a concrete *csvstore.CSVStore, tests can swap in
// this fast, in-memory double instead of touching a real file — a
// concrete demonstration of why coding to interfaces is useful, not just a
// theoretical benefit.
type fakeStore struct {
	mu    sync.Mutex
	tasks map[string]task.Task
}

func newFakeStore() *fakeStore {
	return &fakeStore{tasks: make(map[string]task.Task)}
}

func (f *fakeStore) Create(t task.Task) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.tasks[t.IssueID]; ok {
		return store.ErrAlreadyExists
	}
	f.tasks[t.IssueID] = t
	return nil
}

func (f *fakeStore) Get(issueID string) (task.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.tasks[issueID]
	if !ok {
		return task.Task{}, store.ErrNotFound
	}
	return t, nil
}

func (f *fakeStore) List() ([]task.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	tasks := make([]task.Task, 0, len(f.tasks))
	for _, t := range f.tasks {
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (f *fakeStore) Update(issueID string, fn store.UpdateFunc) (task.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.tasks[issueID]
	if !ok {
		return task.Task{}, store.ErrNotFound
	}
	if err := fn(&t); err != nil {
		return task.Task{}, err
	}
	f.tasks[issueID] = t
	return t, nil
}

func TestCreateTaskDefaults(t *testing.T) {
	svc := New(newFakeStore())

	got, err := svc.CreateTask("ISSUE-1", task.IssueTypeStory, "Add login page")
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if got.Status != task.StatusInWork {
		t.Fatalf("Status = %v, want %v", got.Status, task.StatusInWork)
	}
	if got.DateOfLogCreation.IsZero() {
		t.Fatalf("DateOfLogCreation not stamped")
	}
	if got.DateOfCompletion != nil {
		t.Fatalf("DateOfCompletion should be nil, got %v", got.DateOfCompletion)
	}
}

// TestCreateTaskValidation is a table-driven test: instead of one test
// function per invalid input, a table of cases is looped over with
// t.Run(name, ...) creating an independent, separately-reported subtest for
// each row. This is the idiomatic Go pattern for "same logic, many inputs".
func TestCreateTaskValidation(t *testing.T) {
	cases := []struct {
		name      string
		issueID   string
		issueType task.IssueType
		title     string
		wantErr   error
	}{
		{"empty issue id", "", task.IssueTypeStory, "title", task.ErrInvalidTitle},
		{"invalid issue type", "ISSUE-1", task.IssueType("Bogus"), "title", task.ErrInvalidIssueType},
		{"empty title", "ISSUE-1", task.IssueTypeStory, "", task.ErrInvalidTitle},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := New(newFakeStore())
			_, err := svc.CreateTask(tc.issueID, tc.issueType, tc.title)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v, want error wrapping %v", err, tc.wantErr)
			}
		})
	}
}

func TestUpdateStatusStampsCompletion(t *testing.T) {
	svc := New(newFakeStore())
	if _, err := svc.CreateTask("ISSUE-1", task.IssueTypeStory, "title"); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	got, err := svc.UpdateStatus("ISSUE-1", task.StatusTesting)
	if err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}
	if got.DateOfCompletion != nil {
		t.Fatalf("DateOfCompletion should still be nil after moving to testing")
	}

	got, err = svc.UpdateStatus("ISSUE-1", task.StatusCompleted)
	if err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}
	if got.DateOfCompletion == nil {
		t.Fatalf("DateOfCompletion should be set after completing")
	}
}

func TestUpdateStatusInvalid(t *testing.T) {
	svc := New(newFakeStore())
	if _, err := svc.CreateTask("ISSUE-1", task.IssueTypeStory, "title"); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	_, err := svc.UpdateStatus("ISSUE-1", task.Status("bogus"))
	if !errors.Is(err, task.ErrInvalidStatus) {
		t.Fatalf("got %v, want ErrInvalidStatus", err)
	}
}

func TestAddPRLink(t *testing.T) {
	svc := New(newFakeStore())
	if _, err := svc.CreateTask("ISSUE-1", task.IssueTypeStory, "title"); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	got, err := svc.AddPRLink("ISSUE-1", "https://github.com/org/repo/pull/1")
	if err != nil {
		t.Fatalf("AddPRLink: %v", err)
	}
	if len(got.PRLinks) != 1 {
		t.Fatalf("PRLinks = %v", got.PRLinks)
	}

	_, err = svc.AddPRLink("ISSUE-1", "not-a-url")
	if !errors.Is(err, task.ErrInvalidPRLink) {
		t.Fatalf("got %v, want ErrInvalidPRLink", err)
	}
}
