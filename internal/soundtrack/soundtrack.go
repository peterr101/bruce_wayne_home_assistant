// Package soundtrack plays music quietly behind speech.
package soundtrack

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	// musicVolume is how far the music is turned down, to sit well below the voice.
	musicVolume = "-16dB"
	// musicBeforeSpeech is how long the music plays before the voice starts.
	musicBeforeSpeech = 2 * time.Second
	// musicAfterSpeech is how long the music plays on before it starts to fade.
	musicAfterSpeech = 5 * time.Second
	fadeOut          = 3 * time.Second
	// endingBoost is how much louder the music gets once the voice stops: 1.8 times is 5 dB.
	endingBoost = 1.8
	// endingRise is how long it takes to get there.
	endingRise = 1500 * time.Millisecond
)

// AddMusic returns voice, an audio file, as an MP3 with the music at musicPath behind it. It needs
// ffmpeg.
func AddMusic(ctx context.Context, voice []byte, musicPath string) ([]byte, error) {
	// The rise and the fade are applied to the reversed audio, so they land at the end whatever the
	// length. There, the first `ending` seconds are the music after the speech.
	ending := (musicAfterSpeech + fadeOut).Seconds()
	filter := fmt.Sprintf(
		"[0:a]aformat=sample_rates=44100:channel_layouts=stereo,adelay=%d:all=1,apad=pad_dur=%g[voice];"+
			"[1:a]aformat=sample_rates=44100:channel_layouts=stereo,volume=%s[music];"+
			"[voice][music]amix=inputs=2:duration=first:normalize=0,alimiter=limit=0.95:level=false,"+
			"areverse,volume='1+%g*clip((%g-t)/%g,0,1)':eval=frame,afade=t=in:d=%g,areverse[mix]",
		musicBeforeSpeech.Milliseconds(), ending, musicVolume,
		endingBoost-1, ending, endingRise.Seconds(), fadeOut.Seconds())

	//nolint:gosec // The only variable argument is the path of our own music file.
	command := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error",
		"-i", "pipe:0",
		"-stream_loop", "-1", "-i", musicPath,
		"-filter_complex", filter, "-map", "[mix]",
		"-c:a", "libmp3lame", "-b:a", "192k", "-f", "mp3", "pipe:1")
	var mixed, problems bytes.Buffer
	command.Stdin = bytes.NewReader(voice)
	command.Stdout = &mixed
	command.Stderr = &problems
	if err := command.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg: %w: %s", err, strings.TrimSpace(problems.String()))
	}
	return mixed.Bytes(), nil
}
