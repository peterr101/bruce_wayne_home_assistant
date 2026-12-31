package transcript

import (
	"errors"
	"regexp"
	"strings"
)

var (
	conditionWords = regexp.MustCompile(`(?i)\b(sun|sunny|sunshine|sunlit|clear|cloud|clouds|cloudy|overcast|` +
		`gr[ae]y|fog|foggy|mist|misty|drizzle|drizzling|drizzly|rain|rains|raining|rainy|showers?|wet|` +
		`snow|snows|snowing|snowy|flurries|storms?|stormy|thunder|thunderstorms?|unsettled)\b`)
	visibilityWords = regexp.MustCompile(`(?i)\b(visibility|views?|see|seen|horizon|skyline|haze|hazy)\b`)
	outlookWords    = regexp.MustCompile(`(?i)\b((rest|remainder) of the week|(week|days) (ahead|to come)|` +
		`(coming|next few) (week|days)|outlook)\b`)
)

// checkWeather returns an error if draft gives a temperature without saying what the weather is
// like, now or in the outlook, or leaves out how far one can see.
func checkWeather(draft string, isVisibilityKnown bool) error {
	now, outlook := splitAtOutlook(draft)
	switch {
	case !conditionWords.MatchString(now):
		return errors.New("leaves out today's conditions, such as rain, sun or cloud")
	case isVisibilityKnown && !visibilityWords.MatchString(now):
		return errors.New("leaves out today's visibility")
	case !conditionWords.MatchString(outlook):
		return errors.New("leaves out the conditions in the outlook, such as rain, sun or cloud")
	default:
		return nil
	}
}

// splitAtOutlook splits draft into the sentences before the outlook, and the outlook with the
// sentence after it, where the conditions sometimes follow.
func splitAtOutlook(draft string) (now, outlook string) {
	found := outlookWords.FindStringIndex(draft)
	if found == nil {
		return draft, ""
	}
	start := strings.LastIndex(draft[:found[0]], ". ") + 1
	sentences := strings.SplitAfterN(draft[start:], ". ", 3)
	return draft[:start], strings.Join(sentences[:min(2, len(sentences))], "")
}
