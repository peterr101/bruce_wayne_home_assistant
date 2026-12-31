package transcript

import (
	"ai-home-assist/internal/components/httpclient"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
)

var (
	// preferredModels are name parts, best first. Other models follow, newest first.
	preferredModels = []string{"qwen", "gpt-oss"}
	// Groq's list doesn't say what a model is for, so speech and safety models are known by name.
	nonWritingModels = []string{"whisper", "orpheus", "tts", "guard"}
)

// GroqAuto writes with whichever model Groq offers at the moment, so it keeps working when a model
// is removed. Groq has no default model to ask for.
type GroqAuto struct {
	HTTP    *httpclient.Client
	BaseURL string
	APIKey  string
	// SkipModel is left out, because it has already been tried.
	SkipModel string
}

type groqModel struct {
	ID      string `json:"id"`
	Created int64  `json:"created"`
}

// Name identifies the provider in logs and errors.
func (g *GroqAuto) Name() string { return "any Groq model" }

// Generate returns the reply of the first available model that works.
func (g *GroqAuto) Generate(ctx context.Context, instructions, facts string) (string, error) {
	var list struct {
		Models []groqModel `json:"data"`
	}
	headers := map[string]string{"Authorization": "Bearer " + g.APIKey}
	if err := g.HTTP.GetJSON(ctx, g.BaseURL+"/openai/v1/models", headers, &list); err != nil {
		return "", fmt.Errorf("list the models: %w", err)
	}

	failures := []error{errors.New("no available model worked")}
	for _, id := range rankModels(list.Models, g.SkipModel) {
		groq := Groq{HTTP: g.HTTP, BaseURL: g.BaseURL, APIKey: g.APIKey, Model: id}
		reply, err := groq.Generate(ctx, instructions, facts)
		if err == nil {
			slog.Info("picked a Groq model", "model", id)
			return reply, nil
		}
		failures = append(failures, fmt.Errorf("%s: %w", id, err))
	}
	return "", errors.Join(failures...)
}

// rankModels returns the IDs of the models that can write, best first.
func rankModels(models []groqModel, skip string) []string {
	usable := slices.DeleteFunc(slices.Clone(models), func(model groqModel) bool {
		return model.ID == skip || indexOfPart(nonWritingModels, model.ID) < len(nonWritingModels)
	})
	slices.SortFunc(usable, func(a, b groqModel) int {
		return cmp.Or(
			cmp.Compare(indexOfPart(preferredModels, a.ID), indexOfPart(preferredModels, b.ID)),
			cmp.Compare(b.Created, a.Created),
			cmp.Compare(a.ID, b.ID),
		)
	})
	ids := make([]string, len(usable))
	for i, model := range usable {
		ids[i] = model.ID
	}
	return ids
}

// indexOfPart returns the index of the first part found in id, or len(parts) if there is none.
func indexOfPart(parts []string, id string) int {
	for i, part := range parts {
		if strings.Contains(strings.ToLower(id), part) {
			return i
		}
	}
	return len(parts)
}
