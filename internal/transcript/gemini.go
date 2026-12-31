package transcript

import (
	"ai-home-assist/internal/components/httpclient"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// GeminiBaseURL is the public Gemini API.
const GeminiBaseURL = "https://generativelanguage.googleapis.com"

// Gemini writes with a Google Gemini model.
type Gemini struct {
	HTTP    *httpclient.Client
	BaseURL string
	APIKey  string
	Model   string
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiRequest struct {
	SystemInstruction geminiContent   `json:"system_instruction"`
	Contents          []geminiContent `json:"contents"`
}

type geminiResponse struct {
	Candidates []struct {
		Content      geminiContent `json:"content"`
		FinishReason string        `json:"finishReason"`
	} `json:"candidates"`
}

// Name identifies the provider in logs and errors.
func (g *Gemini) Name() string { return "Gemini" }

// Generate returns the model's reply to facts, following instructions.
func (g *Gemini) Generate(ctx context.Context, instructions, facts string) (string, error) {
	address := fmt.Sprintf("%s/v1beta/models/%s:generateContent", g.BaseURL, url.PathEscape(g.Model))
	headers := map[string]string{"x-goog-api-key": g.APIKey}
	body, err := g.HTTP.PostJSON(ctx, address, headers, geminiRequest{
		SystemInstruction: geminiContent{Parts: []geminiPart{{Text: instructions}}},
		Contents:          []geminiContent{{Role: "user", Parts: []geminiPart{{Text: facts}}}},
	})
	if err != nil {
		return "", err
	}

	var response geminiResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if len(response.Candidates) == 0 {
		return "", errors.New("no text returned")
	}
	candidate := response.Candidates[0]
	if candidate.FinishReason != "STOP" {
		return "", fmt.Errorf("writing stopped early: %s", candidate.FinishReason)
	}
	var text strings.Builder
	for _, part := range candidate.Content.Parts {
		text.WriteString(part.Text)
	}
	return text.String(), nil
}
