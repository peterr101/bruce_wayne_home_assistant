package weather

// describe turns a WMO weather code, as Open-Meteo reports it, into words.
func describe(code int) string {
	switch {
	case code <= 1:
		return "sunny"
	case code == 2:
		return "a mix of sun and cloud"
	case code == 3:
		return "cloudy"
	case code == 45 || code == 48:
		return "foggy"
	case code >= 51 && code <= 57:
		return "drizzle"
	case code >= 61 && code <= 67, code >= 80 && code <= 82:
		return "rain"
	case code >= 71 && code <= 77, code == 85, code == 86:
		return "snow"
	case code >= 95:
		return "thunderstorms"
	default:
		return "unsettled"
	}
}

// describeNow is describe for the present moment, when there may be no sun to mention.
func describeNow(code int, isDay bool) string {
	switch {
	case !isDay && code <= 1:
		return "a clear night"
	case !isDay && code == 2:
		return "partly cloudy"
	default:
		return describe(code)
	}
}

// describeVisibility uses the Met Office's bands for distance in metres. It returns nothing when
// the distance is unknown.
func describeVisibility(metres *float64) string {
	switch {
	case metres == nil:
		return ""
	case *metres < 1_000:
		return "very poor"
	case *metres < 4_000:
		return "poor"
	case *metres < 10_000:
		return "moderate"
	case *metres < 20_000:
		return "good"
	default:
		return "very good"
	}
}
