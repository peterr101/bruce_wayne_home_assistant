package transcript

import (
	"ai-home-assist/internal/market"
	"ai-home-assist/internal/weather"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// fakeProvider answers with each draft in turn, repeating the last, or always fails with err.
type fakeProvider struct {
	drafts []string
	err    error
	hangs  bool
	calls  int
}

func (f *fakeProvider) Name() string { return "fake" }

func (f *fakeProvider) Generate(ctx context.Context, _, _ string) (string, error) {
	f.calls++
	if f.hangs {
		<-ctx.Done()
		return "", ctx.Err()
	}
	if f.err != nil {
		return "", f.err
	}
	return f.drafts[min(f.calls, len(f.drafts))-1], nil
}

func write(t *testing.T, providers ...Provider) string {
	t.Helper()
	writer := Writer{Providers: providers, ProviderTimeout: 50 * time.Millisecond}
	return writer.Write(t.Context(), Briefing{Now: time.Now()})
}

func TestWriteAlwaysOpensWithTheGreetingOnce(t *testing.T) {
	for _, draft := range []string{
		"A clear night.\n", "Welcome home, sir. A clear night.", "welcome home sir, A clear night.",
		"<think>He is\nhome.</think>\nA clear night.",
	} {
		message := write(t, &fakeProvider{drafts: []string{draft}})
		if message != "Welcome home, sir. A clear night." {
			t.Errorf("%q: got %q", draft, message)
		}
	}
}

func TestWriteReplacesADraftWithABannedWord(t *testing.T) {
	provider := &fakeProvider{drafts: []string{"Gotham is quiet.", "All is quiet."}}
	message := write(t, provider)
	if message != "Welcome home, sir. All is quiet." || provider.calls != 2 {
		t.Fatalf("got %q after %d calls", message, provider.calls)
	}
}

func TestWriteRejectsMadeUpFacts(t *testing.T) {
	for _, invented := range []string{"Energy stocks gained one percent.", "It is eight degrees."} {
		message := write(t, &fakeProvider{drafts: []string{invented, "All is quiet."}})
		if message != "Welcome home, sir. All is quiet." {
			t.Errorf("%q: got %q", invented, message)
		}
	}
	known := Briefing{Weather: &weather.Report{}, BestSector: &market.Sector{PercentChange: 0.1436}}
	for draft, isValid := range map[string]bool{
		"Rain, eight degrees. The week ahead is wet. Energy stocks gained zero point one percent.": true,
		"Rain, eight degrees. The week ahead is wet. Energy stocks gained one percent.":            false,
	} {
		if err := check(draft, known); (err == nil) != isValid {
			t.Errorf("%q: got %v", draft, err)
		}
	}
	known.BestSector.PercentChange = 1
	if err := check("Energy stocks gained zero point one percent.", known); err == nil {
		t.Error("one percent was found inside zero point one percent")
	}
}

func TestWriteLeavesTheFallbackAloneWhenTheFirstProviderWorks(t *testing.T) {
	fallback := &fakeProvider{drafts: []string{"From the fallback."}}
	message := write(t, &fakeProvider{drafts: []string{"From the first."}}, fallback)
	if message != "Welcome home, sir. From the first." || fallback.calls != 0 {
		t.Fatalf("got %q, fallback called %d times", message, fallback.calls)
	}
}

func TestWriteFallsBackWhenTheFirstProviderFails(t *testing.T) {
	for name, first := range map[string]*fakeProvider{
		"error":        {err: errors.New("unavailable")},
		"hangs":        {hangs: true},
		"empty":        {drafts: []string{" "}},
		"banned words": {drafts: []string{"Good evening, Mr. Wayne."}},
	} {
		message := write(t, first, &fakeProvider{drafts: []string{"From the fallback."}})
		if message != "Welcome home, sir. From the fallback." {
			t.Errorf("%s: got %q", name, message)
		}
	}
}

func TestWriteUsesTheBuiltInMessageWhenEveryProviderFails(t *testing.T) {
	down := &fakeProvider{err: errors.New("model removed")}
	message := write(t, down, down)
	if !strings.HasPrefix(message, "Welcome home, sir. Do ") || down.calls != 2 {
		t.Fatalf("got %q after %d calls", message, down.calls)
	}
}

func TestPartOfDay(t *testing.T) {
	for hour, want := range map[int][2]string{
		0:  {"the middle of the night", ""},
		5:  {"morning", "breakfast"},
		10: {"late morning", "lunch"},
		13: {"early afternoon", "lunch"},
		14: {"afternoon", "dinner"},
		20: {"evening", "dinner"},
		21: {"late evening", ""},
	} {
		name, nextMeal := partOfDay(time.Date(2026, 12, 31, hour, 0, 0, 0, time.UTC))
		if name != want[0] || nextMeal != want[1] {
			t.Errorf("%d:00: got %q, %q", hour, name, nextMeal)
		}
	}
}

func TestFacts(t *testing.T) {
	now := time.Date(2026, 12, 31, 21, 30, 0, 0, time.UTC)
	briefing := Briefing{
		Now: now,
		Weather: &weather.Report{
			CurrentConditions: "rain", Visibility: "good", CurrentTemperature: 4.1, Unit: "celsius",
			Today: weather.Day{Conditions: "cloudy", High: 5, Low: -3, RainChance: 10},
			Outlook: weather.Outlook{
				Period: "the rest of the week", AverageHigh: 6.4,
				Days: []weather.Day{{Date: now.AddDate(0, 0, 1), Conditions: "sunny", High: 6.4}},
			},
		},
		BestSector: &market.Sector{Name: "energy", PercentChange: 1.24, TradedAt: now.AddDate(0, 0, -1)},
	}
	want := `Local time: Thursday, December 31, 9:30 PM
Part of day: late evening
Weather right now: rain, 4 degrees celsius
Visibility right now: good
Today: cloudy, high 5, low -3, 10 percent chance of precipitation
Outlook for the rest of the week: mostly sunny, average high 6:
- Friday: sunny, high 6
Best performing stock market sector (Wednesday): energy, up one point two percent
`
	if got := briefing.facts(); got != want {
		t.Errorf("got:\n%s", got)
	}

	withoutData := Briefing{Now: now}.facts()
	if strings.Count(withoutData, "unknown") != 2 {
		t.Errorf("missing data should be marked unknown, got:\n%s", withoutData)
	}
}
