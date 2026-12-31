package transcript

import (
	"ai-home-assist/internal/components/httpclient"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestGroqAutoTriesAvailableModelsUntilOneWorks(t *testing.T) {
	var tried []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/openai/v1/models" {
			_, _ = io.WriteString(w, `{"data":[{"id":"openai/gpt-oss-120b"},{"id":"qwen/qwen-next"},{"id":"qwen/old"}]}`)
			return
		}
		var request groqRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		tried = append(tried, request.Model)
		if request.Model == "qwen/qwen-next" {
			http.Error(w, "not on your plan", http.StatusForbidden)
			return
		}
		if request.ReasoningEffort != "" || request.MaxCompletionTokens != 0 {
			t.Errorf("%s was sent a Qwen-only setting", request.Model)
		}
		_, _ = io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"All quiet."}}]}`)
	}))
	defer server.Close()

	auto := GroqAuto{HTTP: httpclient.New(time.Millisecond), BaseURL: server.URL, APIKey: "key", SkipModel: "qwen/old"}
	reply, err := auto.Generate(t.Context(), "instructions", "facts")
	if err != nil || reply != "All quiet." {
		t.Fatalf("got %q, %v", reply, err)
	}
	if want := []string{"qwen/qwen-next", "openai/gpt-oss-120b"}; !slices.Equal(tried, want) {
		t.Fatalf("tried %v, want %v", tried, want)
	}
}

func TestRankModels(t *testing.T) {
	got := rankModels([]groqModel{
		{"whisper-large-v3", 9},
		{"canopylabs/orpheus-v1-english", 9},
		{"playai-tts", 9},
		{"openai/gpt-oss-safeguard-20b", 9},
		{"meta-llama/llama-prompt-guard-2-22m", 9},
		{"llama-3.3-70b-versatile", 1},
		{"minimaxai/minimax-m2.7", 5},
		{"openai/gpt-oss-120b", 2},
		{"qwen/qwen3.8-27b", 3},
		{"qwen/qwen4", 4},
	}, "qwen/qwen3.8-27b")
	want := []string{"qwen/qwen4", "openai/gpt-oss-120b", "minimaxai/minimax-m2.7", "llama-3.3-70b-versatile"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
