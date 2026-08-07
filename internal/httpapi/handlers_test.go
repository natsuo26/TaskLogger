package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"example.com/taskLoggerService/internal/httpapi"
	"example.com/taskLoggerService/internal/service"
	"example.com/taskLoggerService/internal/store/csvstore"
	"example.com/taskLoggerService/internal/task"
)

// This file lives in package httpapi_test (an external test package, note
// the _test suffix) rather than package httpapi. That means it can only see
// httpapi's exported identifiers, exactly like a real client of the
// package would — a useful discipline for testing a public API surface.
//
// These tests wire a real csvstore + real service.TaskService (not a mock)
// behind the router, and drive it purely over HTTP via
// httptest.NewRequest/httptest.NewRecorder. That makes them small
// integration tests: they exercise routing, JSON decoding, service
// validation, and CSV persistence together.

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	st, err := csvstore.New(filepath.Join(t.TempDir(), "tasks.csv"))
	if err != nil {
		t.Fatalf("csvstore.New: %v", err)
	}
	svc := service.New(st)
	return httpapi.NewRouter(httpapi.NewHandlers(svc))
}

func doJSON(t *testing.T, mux http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()

	reqBody := &bytes.Buffer{}
	if body != nil {
		if err := json.NewEncoder(reqBody).Encode(body); err != nil {
			t.Fatalf("marshal request: %v", err)
		}
	}

	req := httptest.NewRequest(method, path, reqBody)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestCreateAndGetTask(t *testing.T) {
	mux := newTestServer(t)

	rec := doJSON(t, mux, http.MethodPost, "/tasks", httpapi.CreateTaskRequest{
		IssueID: "ISSUE-1", IssueType: task.IssueTypeStory, Title: "Add login page",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, mux, http.MethodGet, "/tasks/ISSUE-1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var got task.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.IssueID != "ISSUE-1" || got.Status != task.StatusInWork {
		t.Fatalf("got %+v", got)
	}
}

func TestCreateDuplicateConflict(t *testing.T) {
	mux := newTestServer(t)
	req := httpapi.CreateTaskRequest{IssueID: "ISSUE-1", IssueType: task.IssueTypeStory, Title: "x"}

	doJSON(t, mux, http.MethodPost, "/tasks", req)
	rec := doJSON(t, mux, http.MethodPost, "/tasks", req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409, body = %s", rec.Code, rec.Body.String())
	}
}

func TestGetMissingNotFound(t *testing.T) {
	mux := newTestServer(t)
	rec := doJSON(t, mux, http.MethodGet, "/tasks/nope", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404, body = %s", rec.Code, rec.Body.String())
	}
}

func TestUpdateStatusInvalidBadRequest(t *testing.T) {
	mux := newTestServer(t)
	doJSON(t, mux, http.MethodPost, "/tasks", httpapi.CreateTaskRequest{IssueID: "ISSUE-1", IssueType: task.IssueTypeStory, Title: "x"})

	rec := doJSON(t, mux, http.MethodPatch, "/tasks/ISSUE-1/status", httpapi.UpdateStatusRequest{Status: task.Status("bogus")})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400, body = %s", rec.Code, rec.Body.String())
	}
}

func TestAddPRLinkAndComplete(t *testing.T) {
	mux := newTestServer(t)
	doJSON(t, mux, http.MethodPost, "/tasks", httpapi.CreateTaskRequest{IssueID: "ISSUE-1", IssueType: task.IssueTypeStory, Title: "x"})

	rec := doJSON(t, mux, http.MethodPost, "/tasks/ISSUE-1/pr-links", httpapi.AddPRLinkRequest{PRLink: "https://github.com/org/repo/pull/1"})
	if rec.Code != http.StatusOK {
		t.Fatalf("add pr link status = %d, body = %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, mux, http.MethodPatch, "/tasks/ISSUE-1/status", httpapi.UpdateStatusRequest{Status: task.StatusCompleted})
	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var got task.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.DateOfCompletion == nil {
		t.Fatalf("DateOfCompletion not set")
	}
	if len(got.PRLinks) != 1 {
		t.Fatalf("PRLinks = %v", got.PRLinks)
	}
}
