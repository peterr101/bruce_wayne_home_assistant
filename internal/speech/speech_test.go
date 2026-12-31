package speech

import (
	"ai-home-assist/internal/components/httpclient"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSpeakSendsTheChosenVoiceAndReturnsTheAudio(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer key" || r.Header.Get("model") != "s3-pro-free" {
			t.Errorf("unexpected headers: %v", r.Header)
		}
		var body ttsRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body.Text != "Hello" || body.ReferenceID != "voice" || body.Format != "mp3" {
			t.Errorf("unexpected body: %+v", body)
		}
		_, _ = w.Write([]byte("audio"))
	}))
	defer server.Close()

	client := Client{
		HTTP: httpclient.New(time.Millisecond), BaseURL: server.URL,
		APIKey: "key", Model: "s3-pro-free", VoiceReferenceID: "voice",
	}
	audio, err := client.Speak(t.Context(), "Hello")
	if err != nil || string(audio) != "audio" {
		t.Fatalf("got %q, %v", audio, err)
	}
}
