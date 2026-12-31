// Package speech turns text into spoken audio with Fish Audio.
package speech

import (
	"ai-home-assist/internal/components/httpclient"
	"context"
	"errors"
)

// DefaultBaseURL is the public Fish Audio API.
const DefaultBaseURL = "https://api.fish.audio"

// Client speaks in one voice.
type Client struct {
	HTTP             *httpclient.Client
	BaseURL          string
	APIKey           string
	Model            string
	VoiceReferenceID string
}

type ttsRequest struct {
	Text        string `json:"text"`
	ReferenceID string `json:"reference_id"`
	Format      string `json:"format"`
	Bitrate     int    `json:"mp3_bitrate"`
	Latency     string `json:"latency"`
	Language    string `json:"language"`
}

// Speak returns text as MP3 audio.
func (c *Client) Speak(ctx context.Context, text string) ([]byte, error) {
	headers := map[string]string{
		"Authorization": "Bearer " + c.APIKey,
		"model":         c.Model,
	}
	audio, err := c.HTTP.PostJSON(ctx, c.BaseURL+"/v1/tts", headers, ttsRequest{
		Text:        text,
		ReferenceID: c.VoiceReferenceID,
		Format:      "mp3",
		Bitrate:     192,
		// "normal" is the slowest setting and the best sounding.
		Latency:  "normal",
		Language: "en",
	})
	if err != nil {
		return nil, err
	}
	if len(audio) == 0 {
		return nil, errors.New("no audio returned")
	}
	return audio, nil
}
