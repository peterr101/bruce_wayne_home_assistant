package httpclient

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestPostJSONRetriesTemporaryErrorsWithTheSameBody(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength != int64(len(`"hello"`)) {
			t.Errorf("attempt sent %d bytes", r.ContentLength)
		}
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("done"))
	}))
	defer server.Close()

	body, err := New(time.Millisecond).PostJSON(t.Context(), server.URL, nil, "hello")
	if err != nil || string(body) != "done" {
		t.Fatalf("got %q, %v", body, err)
	}
}

func TestGetJSONDoesNotRetryPermanentErrors(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		http.Error(w, "bad key", http.StatusUnauthorized)
	}))
	defer server.Close()

	err := New(time.Millisecond).GetJSON(t.Context(), server.URL, nil, &struct{}{})
	var status *StatusError
	if !errors.As(err, &status) || status.Code != http.StatusUnauthorized {
		t.Fatalf("got %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("made %d calls", calls.Load())
	}
}
