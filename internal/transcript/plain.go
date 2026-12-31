package transcript

import (
	"ai-home-assist/internal/market"
	"ai-home-assist/internal/weather"
	"fmt"
	"math"
	"strings"
)

// plainMessage fills in a set script, for when no AI model can write one.
func plainMessage(briefing Briefing) string {
	sentences := []string{Greeting}
	if report := briefing.Weather; report != nil {
		visibility := ""
		if report.Visibility != "" {
			visibility = report.Visibility + " visibility, "
		}
		sentences = append(sentences,
			fmt.Sprintf("Current conditions: %s, %s%s, with today's high at %s.", report.CurrentConditions, visibility,
				spokenDegrees(report.CurrentTemperature), spokenDegrees(report.Today.High)),
			fmt.Sprintf("For %s, %s, with highs averaging %s.", report.Outlook.Period,
				summarize(report.Outlook.Days), spokenDegrees(report.Outlook.AverageHigh)))
	}
	if sector := briefing.BestSector; sector != nil {
		sentences = append(sentences, plainSector(sector, tradingDay(sector, briefing.Now)))
	}
	closing := "Do enjoy the rest of your day."
	if _, nextMeal := partOfDay(briefing.Now); nextMeal == "" {
		closing = "Do try to get some rest."
	}
	return strings.Join(append(sentences, closing), " ")
}

func plainSector(sector *market.Sector, day string) string {
	if day != "today" {
		day = "on " + day
	}
	if sector.PercentChange < 0 {
		return fmt.Sprintf("In the stock market, %s held up best %s, down %.1f percent.",
			sector.Name, day, -sector.PercentChange)
	}
	return fmt.Sprintf("In the stock market, %s did best %s, up %.1f percent.", sector.Name, day, sector.PercentChange)
}

// summarize names the conditions that more than half of days share, if any.
func summarize(days []weather.Day) string {
	counts := map[string]int{}
	for _, day := range days {
		counts[day.Conditions]++
		if counts[day.Conditions]*2 > len(days) {
			return "mostly " + day.Conditions
		}
	}
	return "mixed conditions"
}

func spokenDegrees(temperature float64) string {
	rounded := int(math.Round(temperature))
	sign, unit := "", "degrees"
	if rounded < 0 {
		sign, rounded = "minus ", -rounded
	}
	if rounded == 1 {
		unit = "degree"
	}
	return fmt.Sprintf("%s%d %s", sign, rounded, unit)
}
