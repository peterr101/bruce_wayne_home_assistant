package config

import (
	"strings"
	"testing"
)

func setValidEnv(t *testing.T) {
	t.Helper()
	for name, value := range map[string]string{
		"HOME_LATITUDE": "51.5", "HOME_LONGITUDE": "-0.1", "HOME_TIMEZONE": "Europe/London",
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
	if cfg.HomeLatitude != 51.5 || cfg.HomeLongitude != -0.1 || cfg.HomeTimezone.String() != "Europe/London" {
		t.Fatalf("home: got %+v", cfg)
	}
}

func TestLoadReportsEveryProblemAtOnce(t *testing.T) {
	setValidEnv(t)
	t.Setenv("TEMPERATURE_UNIT", "kelvin")
	t.Setenv("GEMINI_API_KEY", " ")
	t.Setenv("HOME_LATITUDE", "90.1")
	t.Setenv("HOME_LONGITUDE", "west")
	t.Setenv("HOME_TIMEZONE", "Nowhere")
	_, err := Load()
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range []string{
		"TEMPERATURE_UNIT", "GEMINI_API_KEY", "HOME_LATITUDE", "HOME_LONGITUDE", "HOME_TIMEZONE",
	} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("%s isn't reported in: %v", name, err)
		}
	}
}
