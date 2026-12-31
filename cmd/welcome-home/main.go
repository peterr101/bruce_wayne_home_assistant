// Command welcome-home writes a spoken welcome message, with the weather and the day's best stock
// market sector, to output/welcome-home.mp3.
package main

import (
	"ai-home-assist/internal/components/httpclient"
	"ai-home-assist/internal/config"
	"ai-home-assist/internal/market"
	"ai-home-assist/internal/soundtrack"
	"ai-home-assist/internal/speech"
	"ai-home-assist/internal/transcript"
	"ai-home-assist/internal/weather"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

const (
	audioPath  = "output/welcome-home.mp3"
	musicPath  = "assets/background-music.wav"
	retryDelay = time.Second
	runTimeout = 3 * time.Minute
	// writeTimeout is how long each AI provider gets before the next one takes over.
	writeTimeout = 30 * time.Second
)

// Where home is. Change all three together.
const (
	homeLatitude  = 0
	homeLongitude = 0
	homeTimezone  = "UTC"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	timezone, err := time.LoadLocation(homeTimezone)
	if err != nil {
		return fmt.Errorf("load the home time zone: %w", err)
	}
	client := httpclient.New(retryDelay)

	writer := transcript.Writer{
		ProviderTimeout: writeTimeout,
		Providers: []transcript.Provider{
			&transcript.Gemini{
				HTTP: client, BaseURL: transcript.GeminiBaseURL, APIKey: cfg.GeminiAPIKey, Model: cfg.GeminiModel,
			},
			&transcript.Groq{
				HTTP: client, BaseURL: transcript.GroqBaseURL, APIKey: cfg.GroqAPIKey, Model: cfg.GroqModel,
			},
			&transcript.GroqAuto{
				HTTP: client, BaseURL: transcript.GroqBaseURL, APIKey: cfg.GroqAPIKey, SkipModel: cfg.GroqModel,
			},
		},
	}
	message := writer.Write(ctx, gatherBriefing(ctx, client, cfg, timezone))
	fmt.Println(message)

	voice := speech.Client{
		HTTP: client, BaseURL: speech.DefaultBaseURL, APIKey: cfg.FishAudioAPIKey,
		Model: cfg.FishAudioModel, VoiceReferenceID: cfg.FishAudioVoiceReferenceID,
	}
	audio, err := voice.Speak(ctx, message)
	if err != nil {
		return fmt.Errorf("create the audio with Fish Audio: %w", err)
	}
	if mixed, err := soundtrack.AddMusic(ctx, audio, musicPath); err != nil {
		slog.Warn("leaving out the music", "error", err)
	} else {
		audio = mixed
	}
	if err := save(audioPath, audio); err != nil {
		return err
	}
	slog.Info("saved the audio", "path", audioPath, "bytes", len(audio))
	return nil
}

// gatherBriefing fetches the weather and the market together. If one fails, the message goes ahead
// without it: a shorter welcome is better than silence.
func gatherBriefing(
	ctx context.Context, client *httpclient.Client, cfg config.Config, timezone *time.Location,
) transcript.Briefing {
	forecasts := weather.Client{
		HTTP: client, BaseURL: weather.DefaultBaseURL, Latitude: homeLatitude, Longitude: homeLongitude,
		Timezone: timezone, TemperatureUnit: cfg.TemperatureUnit,
	}
	stocks := market.Client{HTTP: client, BaseURL: market.DefaultBaseURL, APIKey: cfg.FinnhubAPIKey}

	briefing := transcript.Briefing{Now: time.Now().In(timezone)}
	var group sync.WaitGroup
	group.Go(func() {
		report, err := forecasts.Fetch(ctx)
		if err != nil {
			slog.Warn("leaving out the weather", "error", err)
			return
		}
		briefing.Weather = report
	})
	group.Go(func() {
		sector, err := stocks.BestSector(ctx)
		if err != nil {
			slog.Warn("leaving out the stock market", "error", err)
			return
		}
		briefing.BestSector = sector
	})
	group.Wait()
	return briefing
}

// save writes to a temporary file first, so a player never picks up half an audio file.
func save(path string, data []byte) error {
	//nolint:gosec // The process that plays the audio runs as another user and has to read it.
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create the output folder: %w", err)
	}
	partial := path + ".partial"
	//nolint:gosec // As above.
	if err := os.WriteFile(partial, data, 0o644); err != nil {
		return fmt.Errorf("write the audio file: %w", err)
	}
	if err := os.Rename(partial, path); err != nil {
		return fmt.Errorf("replace the audio file: %w", err)
	}
	return nil
}
