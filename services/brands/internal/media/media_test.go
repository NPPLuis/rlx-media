package media

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    Info
		wantErr bool
	}{
		{
			name: "video with sound",
			raw: `{"streams":[{"codec_type":"video","width":1920,"height":1080,"duration":"12.480000"},
				{"codec_type":"audio","duration":"12.500000"}],"format":{"duration":"12.501234"}}`,
			want: Info{Duration: 12501 * time.Millisecond, Width: 1920, Height: 1080, HasVideo: true, HasAudio: true},
		},
		{
			name: "phone video turned by the display matrix",
			raw: `{"streams":[{"codec_type":"video","width":1920,"height":1080,"side_data_list":[{"rotation":-90}]}],
				"format":{"duration":"3.0"}}`,
			want: Info{Duration: 3 * time.Second, Width: 1080, Height: 1920, HasVideo: true},
		},
		{
			name: "upside down keeps the size",
			raw:  `{"streams":[{"codec_type":"video","width":640,"height":360,"tags":{"rotate":"180"}}],"format":{"duration":"1"}}`,
			want: Info{Duration: time.Second, Width: 640, Height: 360, HasVideo: true},
		},
		{
			name: "rotate tag of older versions",
			raw:  `{"streams":[{"codec_type":"video","width":640,"height":360,"tags":{"rotate":"270"}}],"format":{"duration":"1"}}`,
			want: Info{Duration: time.Second, Width: 360, Height: 640, HasVideo: true},
		},
		{
			name: "music with cover art",
			raw: `{"streams":[{"codec_type":"audio","duration":"200.1"},
				{"codec_type":"video","width":600,"height":600,"disposition":{"attached_pic":1}}],"format":{"duration":"200.100000"}}`,
			want: Info{Duration: 200100 * time.Millisecond, HasAudio: true},
		},
		{
			name: "still image has no duration",
			raw:  `{"streams":[{"codec_type":"video","width":40,"height":30}],"format":{"format_name":"png_pipe"}}`,
			want: Info{Width: 40, Height: 30, HasVideo: true},
		},
		{
			name: "format without duration falls back to the longest stream",
			raw:  `{"streams":[{"codec_type":"audio","duration":"4.25"},{"codec_type":"audio","duration":"N/A"}],"format":{"duration":"N/A"}}`,
			want: Info{Duration: 4250 * time.Millisecond, HasAudio: true},
		},
		{
			name: "first picture stream decides the size",
			raw: `{"streams":[{"codec_type":"video","width":1280,"height":720},{"codec_type":"video","width":320,"height":180}],
				"format":{"duration":"2"}}`,
			want: Info{Duration: 2 * time.Second, Width: 1280, Height: 720, HasVideo: true},
		},
		{
			name: "negative duration is ignored",
			raw:  `{"streams":[{"codec_type":"audio"}],"format":{"duration":"-3"}}`,
			want: Info{HasAudio: true},
		},
		{name: "no streams", raw: `{"streams":[],"format":{"duration":"1"}}`, wantErr: true},
		{name: "no format", raw: `{"streams":[{"codec_type":"audio"}]}`, wantErr: true},
		{name: "not JSON", raw: `oops`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse([]byte(tt.raw))
			if tt.wantErr {
				if !errors.Is(err, ErrUnreadable) {
					t.Fatalf("error = %v, want ErrUnreadable", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if *got != tt.want {
				t.Fatalf("got %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestThumbnailAt(t *testing.T) {
	tests := []struct {
		duration, want time.Duration
	}{
		{0, 0},
		{-time.Second, 0},
		{500 * time.Millisecond, 250 * time.Millisecond},
		{2 * time.Second, time.Second},
		{time.Hour, time.Second},
	}
	for _, tt := range tests {
		if got := ThumbnailAt(tt.duration); got != tt.want {
			t.Errorf("ThumbnailAt(%v) = %v, want %v", tt.duration, got, tt.want)
		}
	}
}

func TestNewMissingProgram(t *testing.T) {
	if _, err := New("no-such-ffprobe-here", "ffmpeg", time.Second); err == nil {
		t.Fatal("want an error for a missing ffprobe")
	}
}

// tools returns the real programs, or skips when FFmpeg is not installed
// (devbox installs it).
func tools(t *testing.T) *Tools {
	t.Helper()
	tl, err := New("ffprobe", "ffmpeg", 30*time.Second)
	if err != nil {
		t.Skip("FFmpeg is not installed:", err)
	}
	return tl
}

// generate runs ffmpeg to write a sample file into dir.
func generate(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	args = append([]string{"-v", "error", "-y"}, append(args, path)...)
	if out, err := exec.Command("ffmpeg", args...).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg %v: %v\n%s", args, err, out)
	}
	return path
}

func TestProbeRealFiles(t *testing.T) {
	tl := tools(t)
	dir := t.TempDir()
	clip := generate(t, dir, "clip.mkv",
		"-f", "lavfi", "-i", "testsrc=size=320x240:rate=25:duration=2",
		"-f", "lavfi", "-i", "sine=duration=2", "-shortest", "-c:a", "flac", "-f", "matroska")
	sound := generate(t, dir, "sound.wav", "-f", "lavfi", "-i", "sine=duration=1.5")
	picture := generate(t, dir, "picture.png", "-f", "lavfi", "-i", "testsrc=size=40x30", "-frames:v", "1")
	text := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(text, []byte("just words, not media\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// A playlist would make FFmpeg open the files it lists.
	playlist := filepath.Join(dir, "list.m3u8")
	if err := os.WriteFile(playlist, []byte("#EXTM3U\n#EXTINF:2,\nclip.mkv\n#EXT-X-ENDLIST\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		path    string
		want    Info
		wantErr bool
	}{
		{"video with sound", clip, Info{Duration: 2 * time.Second, Width: 320, Height: 240, HasVideo: true, HasAudio: true}, false},
		{"sound", sound, Info{Duration: 1500 * time.Millisecond, HasAudio: true}, false},
		{"picture", picture, Info{Width: 40, Height: 30, HasVideo: true}, false},
		{"text", text, Info{}, true},
		{"playlist", playlist, Info{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tl.Probe(context.Background(), tt.path)
			if tt.wantErr {
				if !errors.Is(err, ErrUnreadable) {
					t.Fatalf("error = %v, want ErrUnreadable", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			// Container durations round a little differently per format.
			if diff := got.Duration - tt.want.Duration; diff < -50*time.Millisecond || diff > 50*time.Millisecond {
				t.Errorf("duration = %v, want about %v", got.Duration, tt.want.Duration)
			}
			got.Duration = tt.want.Duration
			if *got != tt.want {
				t.Errorf("got %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestThumbnailRealFile(t *testing.T) {
	tl := tools(t)
	dir := t.TempDir()
	clip := generate(t, dir, "clip.mkv", "-f", "lavfi", "-i", "testsrc=size=640x360:rate=25:duration=1", "-f", "matroska")
	jpeg, err := tl.Thumbnail(context.Background(), clip, ThumbnailAt(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(jpeg, []byte{0xff, 0xd8, 0xff}) {
		t.Fatalf("thumbnail is not a JPEG: % x", jpeg[:min(8, len(jpeg))])
	}
	// Stored files have no extension, as here.
	thumb := filepath.Join(dir, "thumb")
	if err := os.WriteFile(thumb, jpeg, 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := tl.Probe(context.Background(), thumb)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != ThumbnailWidth || info.Height != 180 {
		t.Fatalf("thumbnail is %dx%d, want %dx180", info.Width, info.Height, ThumbnailWidth)
	}

	if _, err := tl.Thumbnail(context.Background(), filepath.Join(dir, "missing.mkv"), 0); err == nil {
		t.Fatal("want an error for a missing file")
	}
}
