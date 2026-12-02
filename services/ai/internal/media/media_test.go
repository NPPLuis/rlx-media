package media

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// ffmpeg returns the FFmpeg on the PATH, skipping the test without one.
func ffmpeg(t *testing.T) FFmpeg {
	t.Helper()
	path, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed; run the tests through devbox")
	}
	return FFmpeg{Path: path}
}

// generate makes a two-second test file with FFmpeg's own sources.
func generate(t *testing.T, f FFmpeg, name string, args ...string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), name)
	full := append([]string{"-nostdin", "-loglevel", "error", "-y"}, args...)
	full = append(full, "-t", "2", out)
	if b, err := exec.Command(f.Path, full...).CombinedOutput(); err != nil {
		t.Fatalf("make %s: %v: %s", name, err, b)
	}
	return out
}

func TestExtractSound(t *testing.T) {
	f := ffmpeg(t)
	video := generate(t, f, "clip.mp4", "-f", "lavfi", "-i", "testsrc=size=320x240:rate=25", "-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000", "-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-ac", "2")
	sound := generate(t, f, "voice.wav", "-f", "lavfi", "-i", "sine=frequency=220:sample_rate=44100")
	silent := generate(t, f, "silent.mp4", "-f", "lavfi", "-i", "testsrc=size=320x240:rate=25", "-c:v", "libx264", "-pix_fmt", "yuv420p")
	text := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(text, []byte("not a recording"), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		in      string
		wantErr error
	}{
		{"video with sound", video, nil},
		{"sound file", sound, nil},
		{"video without sound", silent, ErrNoSound},
		{"not a media file", text, ErrUnreadable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "sound.m4a")
			err := f.ExtractSound(context.Background(), tt.in, out)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			probe, err := exec.Command(filepath.Join(filepath.Dir(f.Path), "ffprobe"), "-v", "error", "-show_entries", "stream=codec_type,codec_name,channels,sample_rate", "-of", "csv=p=0", out).Output()
			if err != nil {
				t.Fatalf("probe: %v", err)
			}
			if got := strings.TrimSpace(string(probe)); got != "aac,audio,16000,1" {
				t.Fatalf("streams = %q, want one mono 16 kHz AAC stream", got)
			}
		})
	}
}

func TestExtractSoundWithoutFFmpeg(t *testing.T) {
	err := FFmpeg{Path: filepath.Join(t.TempDir(), "missing")}.ExtractSound(context.Background(), "in", "out")
	if err == nil || errors.Is(err, ErrUnreadable) || errors.Is(err, ErrNoSound) {
		t.Fatalf("err = %v, want a failure to start", err)
	}
}
