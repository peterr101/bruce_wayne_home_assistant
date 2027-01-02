// Package server lets Home Assistant ask for a new welcome message.
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"
)

const shutdownTimeout = 5 * time.Second

// Handler answers POST /welcome once create has finished, so that a success means the new audio is
// ready to play. It refuses a request while another is running.
func Handler(create func(context.Context) error) http.Handler {
	var running sync.Mutex
	mux := http.NewServeMux()
	mux.HandleFunc("POST /welcome", func(w http.ResponseWriter, r *http.Request) {
		if !running.TryLock() {
			http.Error(w, "already creating a message", http.StatusConflict)
			return
		}
		defer running.Unlock()

		if err := create(r.Context()); err != nil {
			slog.Error("couldn't create the message", "error", err)
			http.Error(w, "couldn't create the message", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

// Run serves handler on address until ctx ends.
func Run(ctx context.Context, address string, handler http.Handler) error {
	server := &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	stopped := make(chan error, 1)
	go func() {
		<-ctx.Done()
		// ctx has already ended, so the shutdown needs time of its own.
		deadline, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()
		stopped <- server.Shutdown(deadline)
	}()

	slog.Info("waiting for requests", "address", address)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return <-stopped
}
