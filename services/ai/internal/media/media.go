// Package media takes the sound out of a video or sound file with FFmpeg,
// so what is sent to a transcription provider is small and in a format it
// reads.
package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

var (
	// ErrNoSound means the file has no sound stream.
	ErrNoSound = errors.New("the file has no sound")
	// ErrUnreadable means FFmpeg could not read the file as video or sound.
	ErrUnreadable = errors.New("the file could not be read as video or sound")
)

// FFmpeg runs the FFmpeg program at Path.
type FFmpeg struct {
	Path string
}

// ExtractSound writes the first sound stream of in to out as mono AAC at
// 16 kHz and 32 kbit/s in an M4A container: enough for speech, and about
// 100 minutes fit in 25 MB.
func (f FFmpeg) ExtractSound(ctx context.Context, in, out string) error {
	cmd := exec.CommandContext(ctx, f.Path,
		"-nostdin", "-hide_banner", "-loglevel", "error", "-y",
		"-i", in,
		"-map", "0:a:0", "-vn", "-sn", "-dn",
		"-ac", "1", "-ar", "16000", "-c:a", "aac", "-b:a", "32k",
		"-f", "mp4", out)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		// FFmpeg could not be started at all.
		return fmt.Errorf("run %s: %w", f.Path, err)
	}
	detail := strings.TrimSpace(stderr.String())
	if strings.Contains(detail, "matches no streams") {
		return fmt.Errorf("%w: %s", ErrNoSound, detail)
	}
	return fmt.Errorf("%w: %s", ErrUnreadable, detail)
}
