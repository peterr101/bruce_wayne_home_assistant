package transcript

import (
	"ai-home-assist/internal/components/httpclient"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// GroqBaseURL is the public Groq API.
const GroqBaseURL = "https://api.groq.com"

const qwenMaxTokens = 400

// Groq writes with one model hosted by Groq.
type Groq struct {
	HTTP    *httpclient.Client
	BaseURL string
	APIKey  string
	Model   string
}

type groqMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type groqRequest struct {
	Model               string        `json:"model"`
	Messages            []groqMessage `json:"messages"`
	ReasoningEffort     string        `json:"reasoning_effort,omitempty"`
	MaxCompletionTokens int           `json:"max_completion_tokens,omitempty"`
}

type groqResponse struct {
	Choices []struct {
		Message      groqMessage `json:"message"`
		FinishReason string      `json:"finish_reason"`
	} `json:"choices"`
}

// Name identifies the provider in logs and errors.
func (g *Groq) Name() string { return g.Model + " on Groq" }

// Generate returns the model's reply to facts, following instructions.
func (g *Groq) Generate(ctx context.Context, instructions, facts string) (string, error) {
	request := groqRequest{
		Model: g.Model,
		Messages: []groqMessage{
			{Role: "system", Content: instructions},
			{Role: "user", Content: facts},
		},
	}
	if strings.HasPrefix(g.Model, "qwen/") {
		// Without reasoning the reply is short enough to cap. Groq counts the cap, not the reply,
		// against the free plan's 1,000 tokens a minute. Other models may need room to reason.
		request.ReasoningEffort = "none"
		request.MaxCompletionTokens = qwenMaxTokens
	}
	headers := map[string]string{"Authorization": "Bearer " + g.APIKey}
	body, err := g.HTTP.PostJSON(ctx, g.BaseURL+"/openai/v1/chat/completions", headers, request)
	if err != nil {
		return "", err
	}

	var response groqResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if len(response.Choices) == 0 {
		return "", errors.New("no text returned")
	}
	choice := response.Choices[0]
	if choice.FinishReason != "stop" {
		return "", fmt.Errorf("writing stopped early: %s", choice.FinishReason)
	}
	return choice.Message.Content, nil
}
