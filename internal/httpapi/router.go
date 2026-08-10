package httpapi

import "net/http"

// NewRouter builds the HTTP route table.
//
// The "METHOD /path/{param}" pattern syntax below is a Go 1.22+ feature of
// the standard library's http.ServeMux — before that, method matching and
// path wildcards required a third-party router (gorilla/mux, chi,
// httprouter). For a service this size, the standard library is now
// sufficient on its own.
//
// PATCH (not PUT) is used for the three single-field update endpoints
// because PUT conventionally means "replace the whole resource" while
// PATCH means "partially update it" — which is exactly what these do.
// POST is used for /pr-links because appending a new link to a collection
// is a creation, not an idempotent replacement.
func NewRouter(h *Handlers) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /tasks", h.CreateTask)
	mux.HandleFunc("GET /tasks", h.ListTasks)
	mux.HandleFunc("GET /tasks/{issueId}", h.GetTask)
	mux.HandleFunc("PATCH /tasks/{issueId}/status", h.UpdateStatus)
	mux.HandleFunc("PATCH /tasks/{issueId}/title", h.UpdateTitle)
	mux.HandleFunc("PATCH /tasks/{issueId}/type", h.UpdateIssueType)
	mux.HandleFunc("POST /tasks/{issueId}/pr-links", h.AddPRLink)

	return mux
}

// CORS wraps a handler with permissive cross-origin headers so a
// browser-based UI served from a different origin (e.g. the Angular dev
// server on localhost:4200) can call this API during local development.
// It also answers the preflight OPTIONS request the browser sends ahead of
// any PATCH/POST carrying a JSON body, since ServeMux has no route for it.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
