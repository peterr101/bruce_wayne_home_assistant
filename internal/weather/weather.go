// Package weather fetches the forecast from Open-Meteo, which is free and needs no key.
package weather

import (
	"ai-home-assist/internal/components/httpclient"
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// DefaultBaseURL is the public Open-Meteo API.
const DefaultBaseURL = "https://api.open-meteo.com"

const forecastDays = 7

// Client fetches forecasts for one place.
type Client struct {
	HTTP            *httpclient.Client
	BaseURL         string
	Latitude        float64
	Longitude       float64
	Timezone        *time.Location
	TemperatureUnit string
}

// Day is the forecast for one day.
type Day struct {
	Date       time.Time
	Conditions string
	High       float64
	Low        float64
	RainChance float64
}

// Outlook covers the days after today.
type Outlook struct {
	Period      string
	Days        []Day
	AverageHigh float64
}

// Report is today's weather and what follows it.
type Report struct {
	CurrentConditions  string
	CurrentTemperature float64
	// Visibility is a word such as "good", or empty when unknown.
	Visibility string
	Unit       string
	Today      Day
	Outlook    Outlook
}

type forecastResponse struct {
	Current struct {
		Temperature float64 `json:"temperature_2m"`
		Code        int     `json:"weather_code"`
		IsDay       int     `json:"is_day"`
		// Visibility is in metres.
		Visibility *float64 `json:"visibility"`
	} `json:"current"`
	Daily struct {
		Dates       []string  `json:"time"`
		Codes       []int     `json:"weather_code"`
		Highs       []float64 `json:"temperature_2m_max"`
		Lows        []float64 `json:"temperature_2m_min"`
		RainChances []float64 `json:"precipitation_probability_max"`
	} `json:"daily"`
}

// Fetch returns today's weather and the outlook.
func (c *Client) Fetch(ctx context.Context) (*Report, error) {
	query := url.Values{
		"latitude":         {strconv.FormatFloat(c.Latitude, 'f', -1, 64)},
		"longitude":        {strconv.FormatFloat(c.Longitude, 'f', -1, 64)},
		"current":          {"temperature_2m,weather_code,is_day,visibility"},
		"daily":            {"weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max"},
		"temperature_unit": {c.TemperatureUnit},
		"timezone":         {c.Timezone.String()},
		"forecast_days":    {strconv.Itoa(forecastDays)},
	}
	var response forecastResponse
	if err := c.HTTP.GetJSON(ctx, c.BaseURL+"/v1/forecast?"+query.Encode(), nil, &response); err != nil {
		return nil, err
	}

	days, err := response.days()
	if err != nil {
		return nil, err
	}
	return &Report{
		CurrentConditions:  describeNow(response.Current.Code, response.Current.IsDay == 1),
		CurrentTemperature: response.Current.Temperature,
		Visibility:         describeVisibility(response.Current.Visibility),
		Unit:               c.TemperatureUnit,
		Today:              days[0],
		Outlook:            outlookAfter(days[0], days[1:]),
	}, nil
}

func (r *forecastResponse) days() ([]Day, error) {
	daily := r.Daily
	count := len(daily.Dates)
	if count != forecastDays || len(daily.Codes) != count || len(daily.Highs) != count ||
		len(daily.Lows) != count || len(daily.RainChances) != count {
		return nil, errors.New("the forecast is missing days")
	}
	days := make([]Day, count)
	for i, text := range daily.Dates {
		date, err := time.Parse(time.DateOnly, text)
		if err != nil {
			return nil, fmt.Errorf("read forecast date: %w", err)
		}
		days[i] = Day{
			Date:       date,
			Conditions: describe(daily.Codes[i]),
			High:       daily.Highs[i],
			Low:        daily.Lows[i],
			RainChance: daily.RainChances[i],
		}
	}
	return days, nil
}

// outlookAfter covers the days through Sunday. From Friday on, too little of the week is left to
// sum up, so it covers every day in the forecast instead.
func outlookAfter(today Day, next []Day) Outlook {
	period := "the week ahead"
	if weekday := today.Date.Weekday(); weekday >= time.Monday && weekday <= time.Thursday {
		period = "the rest of the week"
		next = next[:7-int(weekday)]
	}
	var total float64
	for _, day := range next {
		total += day.High
	}
	return Outlook{Period: period, Days: next, AverageHigh: total / float64(len(next))}
}
