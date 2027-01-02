package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func request(t *testing.T, handler http.Handler, method string) int {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), method, "/welcome", nil))
	return recorder.Code
}

func TestHandlerReportsTheResult(t *testing.T) {
	for want, result := range map[int]error{
		http.StatusNoContent:           nil,
		http.StatusInternalServerError: errors.New("no voice"),
	} {
		handler := Handler(func(context.Context) error { return result })
		if got := request(t, handler, http.MethodPost); got != want {
			t.Errorf("%v: got %d, want %d", result, got, want)
		}
	}
}

func TestHandlerOnlyCreatesOnPost(t *testing.T) {
	handler := Handler(func(context.Context) error {
		t.Error("created a message on GET")
		return nil
	})
	if got := request(t, handler, http.MethodGet); got != http.StatusMethodNotAllowed {
		t.Errorf("got %d", got)
	}
}

func TestHandlerRefusesASecondRequestWhileBusy(t *testing.T) {
	started, finish := make(chan struct{}), make(chan struct{})
	handler := Handler(func(context.Context) error {
		close(started)
		<-finish
		return nil
	})
	first := make(chan int)
	go func() { first <- request(t, handler, http.MethodPost) }()
	<-started
	if got := request(t, handler, http.MethodPost); got != http.StatusConflict {
		t.Errorf("second request: got %d", got)
	}
	close(finish)
	if got := <-first; got != http.StatusNoContent {
		t.Errorf("first request: got %d", got)
	}
}

func TestRunStopsWhenAsked(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error)
	go func() { done <- Run(ctx, "127.0.0.1:0", http.NotFoundHandler()) }()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(shutdownTimeout):
		t.Error("still running")
	}
}
