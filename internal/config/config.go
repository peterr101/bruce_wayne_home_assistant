// Package config reads the program's settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Config holds every setting. The fields match the variables in .env.example.
type Config struct {
	TemperatureUnit string

	FinnhubAPIKey string

	GeminiAPIKey string
	GeminiModel  string

	GroqAPIKey string
	GroqModel  string

	FishAudioAPIKey           string
	FishAudioVoiceReferenceID string
	FishAudioModel            string
}

// Load reads the environment and reports every missing or invalid variable at once.
func Load() (Config, error) {
	var env reader
	cfg := Config{
		TemperatureUnit:           env.oneOf("TEMPERATURE_UNIT", "celsius", "fahrenheit"),
		FinnhubAPIKey:             env.required("FINNHUB_API_KEY"),
		GeminiAPIKey:              env.required("GEMINI_API_KEY"),
		GeminiModel:               env.required("GEMINI_MODEL"),
		GroqAPIKey:                env.required("GROQ_API_KEY"),
		GroqModel:                 env.required("GROQ_MODEL"),
		FishAudioAPIKey:           env.required("FISH_AUDIO_API_KEY"),
		FishAudioVoiceReferenceID: env.required("FISH_AUDIO_VOICE_REFERENCE_ID"),
		FishAudioModel:            env.required("FISH_AUDIO_MODEL"),
	}
	if err := errors.Join(env.problems...); err != nil {
		return Config{}, fmt.Errorf("fix these in .env:\n%w", err)
	}
	return cfg, nil
}

type reader struct {
	problems []error
}

func (r *reader) fail(format string, args ...any) {
	r.problems = append(r.problems, fmt.Errorf(format, args...))
}

func (r *reader) required(name string) string {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		r.fail("%s is empty", name)
	}
	return value
}

func (r *reader) oneOf(name string, allowed ...string) string {
	value := strings.ToLower(r.required(name))
	if value == "" {
		return ""
	}
	for _, option := range allowed {
		if value == option {
			return value
		}
	}
	r.fail("%s must be one of: %s", name, strings.Join(allowed, ", "))
	return ""
}
