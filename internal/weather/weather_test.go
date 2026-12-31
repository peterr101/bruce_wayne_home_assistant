package weather

import (
	"ai-home-assist/internal/components/httpclient"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A Thursday, so the rest of the week is Friday to Sunday.
const thursdayForecast = `{"current":{"temperature_2m":4.1,"weather_code":61,"is_day":0,"visibility":3500},"daily":{
	"time":["2026-12-31","2027-01-01","2027-01-02","2027-01-03","2027-01-04","2027-01-05","2027-01-06"],
	"weather_code":[3,73,2,0,3,3,3],
	"temperature_2m_max":[4.1,3,4,5,40,60,64],
	"temperature_2m_min":[-3.9,0.4,-1,0,1.4,2.5,5.5],
	"precipitation_probability_max":[3,64,60,0,2,12,25]}}`

func fetch(t *testing.T, body string) (*Report, error) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	client := Client{
		HTTP: httpclient.New(time.Millisecond), BaseURL: server.URL,
		Timezone: time.UTC, TemperatureUnit: "celsius",
	}
	return client.Fetch(t.Context())
}

func TestFetchReportsTodayAndTheRestOfTheWeek(t *testing.T) {
	report, err := fetch(t, thursdayForecast)
	if err != nil {
		t.Fatal(err)
	}
	if report.CurrentTemperature != 4.1 || report.CurrentConditions != "rain" || report.Visibility != "poor" || report.Today.Conditions != "cloudy" || report.Today.Low != -3.9 {
		t.Errorf("today: got %+v", report)
	}
	outlook := report.Outlook
	if outlook.Period != "the rest of the week" || len(outlook.Days) != 3 || outlook.AverageHigh != 4 {
		t.Errorf("outlook: got %+v", outlook)
	}
}

func TestDescribeNowNeverMentionsSunAtNight(t *testing.T) {
	for code, want := range map[int]string{0: "a clear night", 2: "partly cloudy", 73: "snow"} {
		if got := describeNow(code, false); got != want {
			t.Errorf("code %d: got %q, want %q", code, got, want)
		}
	}
	if got := describeNow(0, true); got != "sunny" {
		t.Errorf("by day: got %q", got)
	}
}

func TestDescribeVisibility(t *testing.T) {
	for metres, want := range map[float64]string{
		0: "very poor", 1_000: "poor", 4_000: "moderate", 10_000: "good", 21_900: "very good",
	} {
		if got := describeVisibility(&metres); got != want {
			t.Errorf("%.0f metres: got %q, want %q", metres, got, want)
		}
	}
	if got := describeVisibility(nil); got != "" {
		t.Errorf("unknown visibility: got %q", got)
	}
}

func TestFetchRejectsAnIncompleteForecast(t *testing.T) {
	if _, err := fetch(t, `{"daily":{"time":["2026-12-31"]}}`); err == nil {
		t.Fatal("expected an error")
	}
}

func TestOutlookPeriodByWeekday(t *testing.T) {
	monday := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	wantDays := []int{6, 5, 4, 3, 6, 6, 6}
	for offset, want := range wantDays {
		today := Day{Date: monday.AddDate(0, 0, offset)}
		outlook := outlookAfter(today, make([]Day, 6))
		if len(outlook.Days) != want {
			t.Errorf("%s: got %d days, want %d", today.Date.Weekday(), len(outlook.Days), want)
		}
		if isRest := outlook.Period == "the rest of the week"; isRest != (offset <= 3) {
			t.Errorf("%s: got %q", today.Date.Weekday(), outlook.Period)
		}
	}
}
