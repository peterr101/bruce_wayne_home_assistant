package transcript

import "time"

// partOfDay names the part of day and the meal that comes next, which is empty late at night.
func partOfDay(now time.Time) (name, nextMeal string) {
	switch hour := now.Hour(); {
	case hour < 5:
		return "the middle of the night", ""
	case hour < 10:
		return "morning", "breakfast"
	case hour < 12:
		return "late morning", "lunch"
	case hour < 14:
		return "early afternoon", "lunch"
	case hour < 17:
		return "afternoon", "dinner"
	case hour < 21:
		return "evening", "dinner"
	default:
		return "late evening", ""
	}
}
