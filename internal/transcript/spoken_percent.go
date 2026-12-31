package transcript

import (
	"math"
	"strings"
)

var (
	smallNumbers = strings.Fields("zero one two three four five six seven eight nine ten eleven twelve " +
		"thirteen fourteen fifteen sixteen seventeen eighteen nineteen")
	tens = strings.Fields("zero ten twenty thirty forty fifty sixty seventy eighty ninety")
)

// spokenPercent writes the size of a change in words, to one decimal place and without its
// direction: "one point two percent". It handles changes under 100 percent.
func spokenPercent(change float64) string {
	tenths := int(math.Round(math.Abs(change) * 10))
	words := spokenNumber(tenths / 10)
	if tenths%10 != 0 {
		words += " point " + smallNumbers[tenths%10]
	}
	return words + " percent"
}

func spokenNumber(number int) string {
	if number < len(smallNumbers) {
		return smallNumbers[number]
	}
	words := tens[number/10%10]
	if number%10 != 0 {
		words += "-" + smallNumbers[number%10]
	}
	return words
}
