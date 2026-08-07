package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"example.com/taskLoggerService/internal/service"
	"example.com/taskLoggerService/internal/store"
	"example.com/taskLoggerService/internal/task"
)

// Handlers holds the dependencies every HTTP handler needs. Methods are
// defined on this type (rather than being free functions closing over a
// service.TaskService) so router.go can pass them around as plain
// http.HandlerFunc values via method expressions like h.CreateTask.
type Handlers struct {
	svc *service.TaskService
}

func NewHandlers(svc *service.TaskService) *Handlers {
	return &Handlers{svc: svc}
}

func (h *Handlers) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}

	t, err := h.svc.CreateTask(req.IssueID, req.IssueType, req.Title)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (h *Handlers) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.svc.ListTasks()
	if err != nil {
		writeError(w, err)
		return
	}
	if tasks == nil {
		// A nil slice encodes to JSON as `null`, not `[]`. For a list
		// endpoint an empty array is friendlier for UI clients (no need
		// for a special-case null check), so normalize here.
		tasks = []task.Task{}
	}
	writeJSON(w, http.StatusOK, tasks)
}

func (h *Handlers) GetTask(w http.ResponseWriter, r *http.Request) {
	// r.PathValue reads a `{issueId}` wildcard captured by the route
	// pattern registered in router.go — part of Go 1.22's enhanced
	// http.ServeMux, no third-party router needed.
	issueID := r.PathValue("issueId")

	t, err := h.svc.GetTask(issueID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *Handlers) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	issueID := r.PathValue("issueId")

	var req UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}

	t, err := h.svc.UpdateStatus(issueID, req.Status)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *Handlers) UpdateTitle(w http.ResponseWriter, r *http.Request) {
	issueID := r.PathValue("issueId")

	var req UpdateTitleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}

	t, err := h.svc.UpdateTitle(issueID, req.Title)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *Handlers) UpdateIssueType(w http.ResponseWriter, r *http.Request) {
	issueID := r.PathValue("issueId")

	var req UpdateIssueTypeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}

	t, err := h.svc.UpdateIssueType(issueID, req.IssueType)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *Handlers) AddPRLink(w http.ResponseWriter, r *http.Request) {
	issueID := r.PathValue("issueId")

	var req AddPRLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}

	t, err := h.svc.AddPRLink(issueID, req.PRLink)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// writeJSON sets the Content-Type header before WriteHeader (headers must
// be set before the status code is written — once WriteHeader is called,
// the header map is flushed and further Header().Set calls have no
// effect), then encodes v as the response body.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("httpapi: encode response: %v", err)
	}
}

// writeError is the single place service-layer errors get translated into
// HTTP status codes. errors.Is walks the fmt.Errorf("...: %w", ...) chain
// built up by the service layer, so this still matches correctly even
// though the error it's given has several layers of wrapping around the
// original sentinel from the task or store package.
func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeJSON(w, http.StatusNotFound, ErrorResponse{Error: err.Error()})
	case errors.Is(err, store.ErrAlreadyExists):
		writeJSON(w, http.StatusConflict, ErrorResponse{Error: err.Error()})
	case errors.Is(err, task.ErrInvalidStatus),
		errors.Is(err, task.ErrInvalidIssueType),
		errors.Is(err, task.ErrInvalidTitle),
		errors.Is(err, task.ErrInvalidPRLink):
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
	default:
		// Deliberately don't leak the raw internal error (which might
		// contain file paths or other implementation details) to the
		// client — log it server-side and return a generic message
		// instead.
		log.Printf("httpapi: internal error: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
	}
}
