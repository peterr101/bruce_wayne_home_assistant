package soundtrack

import (
	"bytes"
	"encoding/binary"
	"math"
	"os/exec"
	"path/filepath"
	"testing"
)

const sampleRate = 8000

func ffmpeg(t *testing.T, input []byte, args ...string) []byte {
	t.Helper()
	command := exec.CommandContext(t.Context(), "ffmpeg", append([]string{"-loglevel", "error"}, args...)...)
	command.Stdin = bytes.NewReader(input)
	output, err := command.Output()
	if err != nil {
		t.Fatalf("ffmpeg: %v", err)
	}
	return output
}

// loudness returns the average level of samples between two times, in seconds.
func loudness(samples []int16, from, to float64) float64 {
	var total float64
	window := samples[int(from*sampleRate):int(to*sampleRate)]
	for _, sample := range window {
		total += float64(sample) * float64(sample)
	}
	return math.Sqrt(total / float64(len(window)))
}

func TestAddMusicPlaysBeforeTheSpeechThenRisesAndFades(t *testing.T) {
	// The music is shorter than the result, so it also has to repeat.
	music := filepath.Join(t.TempDir(), "music.wav")
	ffmpeg(t, nil, "-f", "lavfi", "-i", "sine=frequency=300:duration=4", music)
	voice := ffmpeg(t, nil, "-f", "lavfi", "-i", "sine=frequency=500:duration=2", "-f", "mp3", "pipe:1")

	mixed, err := AddMusic(t.Context(), voice, music)
	if err != nil {
		t.Fatal(err)
	}
	raw := ffmpeg(t, mixed, "-i", "pipe:0", "-ac", "1", "-ar", "8000", "-f", "s16le", "pipe:1")
	samples := make([]int16, len(raw)/2)
	if err := binary.Read(bytes.NewReader(raw), binary.LittleEndian, samples); err != nil {
		t.Fatal(err)
	}

	if seconds := float64(len(samples)) / sampleRate; math.Abs(seconds-12) > 0.2 {
		t.Fatalf("lasts %.2f seconds, want 2 of music, 2 of speech, 5 of music and a fade of 3", seconds)
	}
	intro, speech := loudness(samples, 0.5, 1.5), loudness(samples, 2.5, 3.5)
	risen, beforeFade := loudness(samples, 5.7, 6.7), loudness(samples, 8, 8.8)
	if intro < 100 || speech < 3*intro {
		t.Errorf("the music should be quiet but audible: speech %.0f, music %.0f", speech, intro)
	}
	if rise := risen / intro; math.Abs(rise-endingBoost) > 0.15 {
		t.Errorf("the music got %.2f times louder after the speech, want %.2f", rise, endingBoost)
	}
	if math.Abs(risen-beforeFade) > risen/10 {
		t.Errorf("the music should hold its level until the fade: %.0f, then %.0f", risen, beforeFade)
	}
	if end := loudness(samples, 11.7, 11.9); end > beforeFade/5 {
		t.Errorf("the music should fade out: %.0f at the end, from %.0f", end, beforeFade)
	}
}

func TestAddMusicReportsAMissingFile(t *testing.T) {
	voice := ffmpeg(t, nil, "-f", "lavfi", "-i", "sine=duration=1", "-f", "mp3", "pipe:1")
	if _, err := AddMusic(t.Context(), voice, "missing.wav"); err == nil {
		t.Fatal("expected an error")
	}
}
