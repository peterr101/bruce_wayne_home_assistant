package transcript

import (
	"ai-home-assist/internal/components/httpclient"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// serve answers every request with reply, after checking its path, one header and its body.
func serve(t *testing.T, path, header, headerValue string, wantInBody []string, reply string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path || r.Header.Get(header) != headerValue {
			t.Errorf("unexpected request to %s", r.URL.Path)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		for _, want := range wantInBody {
			if !strings.Contains(string(body), want) {
				t.Errorf("%s isn't in the request: %s", want, body)
			}
		}
		_, _ = io.WriteString(w, reply)
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestGemini(t *testing.T) {
	for reply, want := range map[string]string{
		`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"All "},{"text":"quiet."}]}}]}`: "All quiet.",
		`{"candidates":[{"finishReason":"MAX_TOKENS","content":{"parts":[{"text":"All"}]}}]}`:              "",
		`{"candidates":[]}`: "",
	} {
		address := serve(t, "/v1beta/models/test-model:generateContent", "x-goog-api-key", "key",
			[]string{`"system_instruction":{"parts":[{"text":"instructions"}]}`, `"text":"facts"`}, reply)
		gemini := Gemini{HTTP: httpclient.New(time.Millisecond), BaseURL: address, APIKey: "key", Model: "test-model"}
		got, err := gemini.Generate(t.Context(), "instructions", "facts")
		if got != want || (err == nil) != (want != "") {
			t.Errorf("%s: got %q, %v", reply, got, err)
		}
	}
}

func TestGroq(t *testing.T) {
	for reply, want := range map[string]string{
		`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"All quiet."}}]}`: "All quiet.",
		`{"choices":[{"finish_reason":"length","message":{"role":"assistant","content":"All"}}]}`:      "",
		`{"choices":[]}`: "",
	} {
		address := serve(t, "/openai/v1/chat/completions", "Authorization", "Bearer key", []string{
			`"model":"qwen/test"`, `{"role":"system","content":"instructions"}`, `{"role":"user","content":"facts"}`,
			`"reasoning_effort":"none"`, `"max_completion_tokens":400`,
		}, reply)
		groq := Groq{HTTP: httpclient.New(time.Millisecond), BaseURL: address, APIKey: "key", Model: "qwen/test"}
		got, err := groq.Generate(t.Context(), "instructions", "facts")
		if got != want || (err == nil) != (want != "") {
			t.Errorf("%s: got %q, %v", reply, got, err)
		}
	}
}
