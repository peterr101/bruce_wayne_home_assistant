package transcript

import "testing"

func TestSpokenPercent(t *testing.T) {
	for change, want := range map[float64]string{
		0.1436: "zero point one percent",
		-1.24:  "one point two percent",
		0.96:   "one percent",
		0.02:   "zero percent",
		12.5:   "twelve point five percent",
		21.3:   "twenty-one point three percent",
	} {
		if got := spokenPercent(change); got != want {
			t.Errorf("%g: got %q, want %q", change, got, want)
		}
	}
}
