// Command server is the composition root: the one place that knows about
// every layer of the application and wires them together. Nothing else in
// the codebase constructs a csvstore.CSVStore, a service.TaskService, or an
// httpapi.Handlers directly — main is where the concrete dependency graph
// is decided, everywhere else only sees interfaces.
package main

import (
	"errors"
	"flag"
	"log"
	"net/http"
	"time"

	"example.com/taskLoggerService/internal/httpapi"
	"example.com/taskLoggerService/internal/service"
	"example.com/taskLoggerService/internal/store/csvstore"
)

func main() {
	dataPath := flag.String("data", "data/tasks.csv", "path to CSV data file")
	addr := flag.String("addr", ":48173", "HTTP listen address")
	flag.Parse()

	// Wiring is strictly bottom-up: store -> service -> handlers -> mux ->
	// server. Each layer only knows about the interface/type immediately
	// below it (service depends on store.Store, not on csvstore directly;
	// handlers depends on *service.TaskService).
	st, err := csvstore.New(*dataPath)
	if err != nil {
		log.Fatalf("init store: %v", err)
	}

	svc := service.New(st)
	handlers := httpapi.NewHandlers(svc)
	mux := httpapi.NewRouter(handlers)

	// Building http.Server explicitly (instead of calling the package-level
	// http.ListenAndServe(addr, mux)) is what lets us set
	// ReadHeaderTimeout. Without a timeout, a client that opens a
	// connection and sends headers one byte at a time can tie up a
	// goroutine indefinitely (a "slowloris" attack) — worth defending
	// against even in a learning project.
	srv := &http.Server{
		Addr:              *addr,
		Handler:           httpapi.CORS(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("listening on %s (data file: %s)", *addr, *dataPath)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}
