// Package transcript has an AI model write the welcome message.
package transcript

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"
)

// Greeting opens every message. It is added in code so that it never varies.
const Greeting = "Welcome home, sir."

const maxDrafts = 3

//go:embed system_prompt.md
var systemPrompt string

var (
	reasoning       = regexp.MustCompile(`(?s)<think>.*</think>`)
	leadingGreeting = regexp.MustCompile(`(?i)^["“]?welcome home,? sir[.,!]?\s*`)
	bannedWords     = regexp.MustCompile(
		`(?i)\b(bat ?man|bat ?cave|bat ?mobile|bat ?signal|gotham|wayne|bruce|alfred|dark knight|caped|vigilante|superhero|joker)\b`)
)

// Words that can only be invented when the weather or the market is missing from the briefing.
var (
	weatherClaims = regexp.MustCompile(`(?i)\b(degrees?|forecast)\b`)
	marketClaims  = regexp.MustCompile(`(?i)\b(stocks?|markets?|sectors?)\b`)
)

// Provider is an AI model that can write the message.
type Provider interface {
	Name() string
	Generate(ctx context.Context, instructions, facts string) (string, error)
}

// Writer writes welcome messages.
type Writer struct {
	// Providers are tried in order until one succeeds.
	Providers []Provider
	// ProviderTimeout limits each provider, so that one that hangs leaves time for the next.
	ProviderTimeout time.Duration
}

// Write returns the full message to speak, starting with Greeting. If every provider fails, it
// returns a set script filled in with the facts, so there is always something to say.
func (w *Writer) Write(ctx context.Context, briefing Briefing) string {
	for _, provider := range w.Providers {
		message, err := w.writeWith(ctx, provider, briefing)
		if err == nil {
			slog.Info("wrote the message", "provider", provider.Name())
			return message
		}
		slog.Warn("couldn't write the message", "provider", provider.Name(), "error", err)
	}
	slog.Warn("using the built-in message, because no AI model could write one")
	return plainMessage(briefing)
}

// writeWith throws away a draft that breaks a rule and asks for another, saying what was wrong.
func (w *Writer) writeWith(ctx context.Context, provider Provider, briefing Briefing) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, w.ProviderTimeout)
	defer cancel()

	facts := briefing.facts()
	var problem error
	for range maxDrafts {
		reply, err := provider.Generate(ctx, systemPrompt, facts)
		if err != nil {
			return "", err
		}
		draft := clean(reply)
		if draft == "" {
			return "", errors.New("the text returned was empty")
		}
		if problem = check(draft, briefing); problem == nil {
			return Greeting + " " + draft, nil
		}
		slog.Info("asking for another draft", "provider", provider.Name(), "because", problem)
		facts = fmt.Sprintf("%s\nYour last draft was rejected because it %v. Fix that in this one.\n", briefing.facts(), problem)
	}
	return "", fmt.Errorf("all %d drafts were rejected, the last because it %w", maxDrafts, problem)
}

// clean puts reply on one line and drops what must not be read aloud: the model's reasoning, and the
// greeting if the model wrote it anyway.
func clean(reply string) string {
	reply = reasoning.ReplaceAllString(reply, "")
	return leadingGreeting.ReplaceAllString(strings.Join(strings.Fields(reply), " "), "")
}

// check returns why draft can't be used, or nil if it can.
func check(draft string, briefing Briefing) error {
	switch {
	case bannedWords.MatchString(draft):
		return errors.New("mentions a banned word")
	case briefing.Weather == nil && weatherClaims.MatchString(draft):
		return errors.New("makes up the weather")
	case briefing.BestSector == nil && marketClaims.MatchString(draft):
		return errors.New("makes up the stock market")
	case briefing.BestSector != nil && marketClaims.MatchString(draft) &&
		!containsPhrase(draft, spokenPercent(briefing.BestSector.PercentChange)):
		return errors.New("gets the stock market figure wrong")
	case briefing.Weather != nil:
		return checkWeather(draft, briefing.Weather.Visibility != "")
	default:
		return nil
	}
}

// containsPhrase ignores case, and won't find "one percent" inside "zero point one percent".
func containsPhrase(text, phrase string) bool {
	text, phrase = strings.ToLower(text), strings.ToLower(phrase)
	for {
		before, after, found := strings.Cut(text, phrase)
		if !found {
			return false
		}
		if !strings.HasSuffix(before, "point ") && !strings.HasSuffix(before, "-") {
			return true
		}
		text = after
	}
}
