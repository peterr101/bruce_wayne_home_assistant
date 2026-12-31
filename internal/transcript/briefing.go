package transcript

import (
	"ai-home-assist/internal/market"
	"ai-home-assist/internal/weather"
	"fmt"
	"strings"
	"time"
)

// Briefing is what the welcome message can mention. Weather or BestSector is nil when it couldn't
// be fetched.
type Briefing struct {
	Now        time.Time
	Weather    *weather.Report
	BestSector *market.Sector
}

func (b Briefing) facts() string {
	var facts strings.Builder
	fmt.Fprintf(&facts, "Local time: %s\n", b.Now.Format("Monday, January 2, 3:04 PM"))
	name, nextMeal := partOfDay(b.Now)
	fmt.Fprintf(&facts, "Part of day: %s\n", name)
	if nextMeal != "" {
		fmt.Fprintf(&facts, "Next meal: %s\n", nextMeal)
	}
	if b.Weather != nil {
		writeWeather(&facts, b.Weather)
	} else {
		facts.WriteString("Weather: unknown. Say nothing about the weather.\n")
	}
	if b.BestSector != nil {
		writeSector(&facts, b.BestSector, b.Now)
	} else {
		facts.WriteString("Stock market: unknown. Say nothing about the stock market.\n")
	}
	return facts.String()
}

func writeWeather(facts *strings.Builder, report *weather.Report) {
	today := report.Today
	fmt.Fprintf(facts, "Weather right now: %s, %.0f degrees %s\n",
		report.CurrentConditions, report.CurrentTemperature, report.Unit)
	if report.Visibility != "" {
		fmt.Fprintf(facts, "Visibility right now: %s\n", report.Visibility)
	}
	fmt.Fprintf(facts, "Today: %s, high %.0f, low %.0f, %.0f percent chance of precipitation\n",
		today.Conditions, today.High, today.Low, today.RainChance)

	outlook := report.Outlook
	fmt.Fprintf(facts, "Outlook for %s: %s, average high %.0f:\n",
		outlook.Period, summarize(outlook.Days), outlook.AverageHigh)
	for _, day := range outlook.Days {
		fmt.Fprintf(facts, "- %s: %s, high %.0f\n", day.Date.Weekday(), day.Conditions, day.High)
	}
}

func writeSector(facts *strings.Builder, sector *market.Sector, now time.Time) {
	direction := "up"
	if sector.PercentChange < 0 {
		direction = "down"
	}
	fmt.Fprintf(facts, "Best performing stock market sector (%s): %s, %s %s\n",
		tradingDay(sector, now), sector.Name, direction, spokenPercent(sector.PercentChange))
}

// tradingDay is "today", or the weekday of the latest trading day when the market hasn't traded today.
func tradingDay(sector *market.Sector, now time.Time) string {
	tradedAt := sector.TradedAt.In(now.Location())
	if tradedAt.Format(time.DateOnly) == now.Format(time.DateOnly) {
		return "today"
	}
	return tradedAt.Weekday().String()
}
