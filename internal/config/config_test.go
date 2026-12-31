package config

import (
	"strings"
	"testing"
)

func setValidEnv(t *testing.T) {
	t.Helper()
	for name, value := range map[string]string{
		"TEMPERATURE_UNIT": "Celsius", "FINNHUB_API_KEY": "a", "GEMINI_API_KEY": "b", "GEMINI_MODEL": "c",
		"GROQ_API_KEY": "g", "GROQ_MODEL": "h",
		"FISH_AUDIO_API_KEY": "d", "FISH_AUDIO_VOICE_REFERENCE_ID": "e", "FISH_AUDIO_MODEL": "f",
	} {
		t.Setenv(name, value)
	}
}

func TestLoadReadsEverySetting(t *testing.T) {
	setValidEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TemperatureUnit != "celsius" || cfg.FishAudioVoiceReferenceID != "e" {
		t.Fatalf("got %+v", cfg)
	}
}

func TestLoadReportsEveryProblemAtOnce(t *testing.T) {
	setValidEnv(t)
	t.Setenv("TEMPERATURE_UNIT", "kelvin")
	t.Setenv("GEMINI_API_KEY", " ")
	_, err := Load()
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range []string{"TEMPERATURE_UNIT", "GEMINI_API_KEY"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("%s isn't reported in: %v", name, err)
		}
	}
}
