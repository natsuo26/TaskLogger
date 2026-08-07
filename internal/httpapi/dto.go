package httpapi

import "example.com/taskLoggerService/internal/task"

// These are the request-body shapes for each endpoint. Responses reuse
// task.Task directly (its json tags already define the wire shape) — the
// simplest option at this project's size. A larger public API would keep
// separate response DTOs so the wire contract and the internal domain
// model could evolve independently, but that's premature complexity here.

type CreateTaskRequest struct {
	IssueID   string         `json:"issueId"`
	IssueType task.IssueType `json:"issueType"`
	Title     string         `json:"title"`
}

type UpdateStatusRequest struct {
	Status task.Status `json:"status"`
}

type UpdateTitleRequest struct {
	Title string `json:"title"`
}

type UpdateIssueTypeRequest struct {
	IssueType task.IssueType `json:"issueType"`
}

type AddPRLinkRequest struct {
	PRLink string `json:"prLink"`
}

// ErrorResponse is the JSON body returned on any error.
type ErrorResponse struct {
	Error string `json:"error"`
}
