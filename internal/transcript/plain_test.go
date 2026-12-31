package transcript

import (
	"ai-home-assist/internal/market"
	"ai-home-assist/internal/weather"
	"testing"
	"time"
)

func TestPlainMessage(t *testing.T) {
	afternoon := time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC)
	briefing := Briefing{
		Now: afternoon,
		Weather: &weather.Report{
			CurrentConditions: "rain", CurrentTemperature: -0.4, Visibility: "poor", Today: weather.Day{High: 1.2},
			Outlook: weather.Outlook{
				Period: "the rest of the week", AverageHigh: -2.6,
				Days: []weather.Day{{Conditions: "snow"}, {Conditions: "cloudy"}, {Conditions: "snow"}},
			},
		},
		BestSector: &market.Sector{Name: "energy", PercentChange: 1.24, TradedAt: afternoon},
	}
	want := "Welcome home, sir. Current conditions: rain, poor visibility, 0 degrees, with today's high at 1 degree. " +
		"For the rest of the week, mostly snow, with highs averaging minus 3 degrees. " +
		"In the stock market, energy did best today, up 1.2 percent. Do enjoy the rest of your day."
	if got := plainMessage(briefing); got != want {
		t.Errorf("got:  %s\nwant: %s", got, want)
	}

	lateOnADownDay := Briefing{
		Now:        time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC),
		BestSector: &market.Sector{Name: "utilities", PercentChange: -0.3, TradedAt: afternoon.AddDate(0, 0, -1)},
	}
	want = "Welcome home, sir. In the stock market, utilities held up best on Wednesday, down 0.3 percent. " +
		"Do try to get some rest."
	if got := plainMessage(lateOnADownDay); got != want {
		t.Errorf("got:  %s\nwant: %s", got, want)
	}
}

func TestSummarizeWithoutAMajority(t *testing.T) {
	if got := summarize([]weather.Day{{Conditions: "rain"}, {Conditions: "sunny"}}); got != "mixed conditions" {
		t.Errorf("got %q", got)
	}
}
