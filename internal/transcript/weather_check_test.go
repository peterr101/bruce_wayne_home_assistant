package transcript

import "testing"

func TestCheckWeather(t *testing.T) {
	const (
		now     = "Drizzle is falling, at eight degrees, with good visibility. "
		outlook = "The rest of the week brings snow, with highs averaging six degrees. "
		closing = "Energy led the market. Watch the rain, sir."
	)
	for draft, isValid := range map[string]bool{
		now + outlook + closing: true,
		now + "The days ahead stay cool. Expect snow and fog, near six degrees. " + closing: true,
		"It is eight degrees, with good visibility. " + outlook + closing:                   false,
		"Drizzle is falling, at eight degrees. " + outlook + closing:                        false,
		now + "The rest of the week looks to average six degrees. " + closing:               false,
		now + closing: false,
	} {
		if err := checkWeather(draft, true); (err == nil) != isValid {
			t.Errorf("%q: got %v", draft, err)
		}
	}
	if err := checkWeather("Drizzle is falling. "+outlook, false); err != nil {
		t.Errorf("unknown visibility was required: %v", err)
	}
}
