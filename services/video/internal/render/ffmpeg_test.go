package render

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/timeline"
)

// These tests run the real FFmpeg and are skipped when it is not installed.
// devbox provides it.

func needFFmpeg(t *testing.T) *Renderer {
	t.Helper()
	r, err := New("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	return r
}

func ffmpegRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("ffmpeg", append([]string{"-hide_banner", "-v", "error", "-y"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg %v: %v\n%s", args, err, out)
	}
}

// makeSources writes the files the sample timeline uses, named without an
// extension like the stored sources: a red and a blue clip with a tone, a
// green 1:1 still and a tone without picture.
func makeSources(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "sources"), 0o755); err != nil {
		t.Fatal(err)
	}
	clip := func(name, c string, hz int) {
		ffmpegRun(t, dir, "-f", "lavfi", "-i", "color=c="+c+":s=320x180:r=30:d=4",
			"-f", "lavfi", "-i", "sine=frequency="+strconv.Itoa(hz)+":duration=4",
			"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest", "-f", "mp4", "sources/"+name)
	}
	clip("red", "red", 440)
	clip("blue", "blue", 660)
	ffmpegRun(t, dir, "-f", "lavfi", "-i", "color=c=lime:s=100x100", "-frames:v", "1", "-f", "image2", "-c:v", "png", "sources/green")
	ffmpegRun(t, dir, "-f", "lavfi", "-i", "sine=frequency=220:duration=4", "-c:a", "libmp3lame", "-f", "mp3", "sources/tone")
}

func fonts(t *testing.T) Fonts {
	t.Helper()
	dir, err := filepath.Abs("../../fonts")
	if err != nil {
		t.Fatal(err)
	}
	return Fonts{Regular: filepath.Join(dir, "Geist-Regular.ttf"), SemiBold: filepath.Join(dir, "Geist-SemiBold.ttf")}
}

// frameAt decodes the output's frame at the given time, for 30 fps.
func frameAt(t *testing.T, path string, at time.Duration) image.Image {
	t.Helper()
	var out bytes.Buffer
	// Selecting the frame by number is exact; seeking with -ss can land a
	// frame or more off.
	frame := int(at.Seconds()*30 + 0.5)
	cmd := exec.Command("ffmpeg", "-hide_banner", "-v", "error", "-i", path,
		"-vf", fmt.Sprintf(`select=eq(n\,%d)`, frame), "-frames:v", "1", "-f", "image2pipe", "-c:v", "png", "pipe:1")
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("frame at %v: %v", at, err)
	}
	img, err := png.Decode(&out)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

type rgb struct{ r, g, b int }

func colorAt(img image.Image, x, y int) rgb {
	r, g, b, _ := color.NRGBAModel.Convert(img.At(x, y)).RGBA()
	return rgb{int(r >> 8), int(g >> 8), int(b >> 8)}
}

func near(c, want rgb) bool {
	d := func(a, b int) int {
		if a > b {
			return a - b
		}
		return b - a
	}
	return d(c.r, want.r) < 40 && d(c.g, want.g) < 40 && d(c.b, want.b) < 40
}

var (
	red   = rgb{255, 0, 0}
	blue  = rgb{0, 0, 255}
	green = rgb{0, 255, 0}
	black = rgb{0, 0, 0}
	white = rgb{255, 255, 255}
)

func parse(t *testing.T, raw string) *timeline.Document {
	t.Helper()
	doc, _, problems := timeline.Parse([]byte(raw))
	if problems != nil {
		t.Fatalf("sample timeline is invalid: %v", problems)
	}
	return doc
}

func probeDuration(t *testing.T, path string) (float64, string) {
	t.Helper()
	out, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "format=duration:stream=codec_type,width,height", "-of", "json", path).Output()
	if err != nil {
		t.Fatal(err)
	}
	var probe struct {
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
		Streams []struct {
			CodecType string `json:"codec_type"`
			Width     int    `json:"width"`
			Height    int    `json:"height"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(out, &probe); err != nil {
		t.Fatal(err)
	}
	d, _ := strconv.ParseFloat(probe.Format.Duration, 64)
	var kinds []string
	for _, s := range probe.Streams {
		k := s.CodecType
		if s.Width > 0 {
			k += fmt.Sprintf(" %dx%d", s.Width, s.Height)
		}
		kinds = append(kinds, k)
	}
	return d, strings.Join(kinds, ", ")
}

func TestRenderTimeline(t *testing.T) {
	r := needFFmpeg(t)
	dir := t.TempDir()
	makeSources(t, dir)

	// 0–2 s red; 2–4 s blue wiping in over red's last frame for 1 s;
	// 4–5 s nothing; 5–6 s the green still fading in. A text track above
	// shows a white box from 0.5 to 1.5 s; an audio track plays the tone.
	doc := parse(t, `{"tracks": [
		{"id": "titles", "kind": "text", "name": "Titles", "items": [
			{"id": "t1", "type": "text", "start": 500, "end": 1500, "text": "Hi: 100% {x}\nthere", "x": 0.25, "y": 0.25,
			 "size": 20, "color": "#000000", "background": "#ffffff", "weight": 600}
		]},
		{"id": "main", "kind": "video", "name": "Video", "items": [
			{"id": "c1", "type": "clip", "resource_id": "01a30000-0000-7000-8000-000000000001", "media": "video", "start": 0, "end": 2000, "offset": 500},
			{"id": "c2", "type": "clip", "resource_id": "01a30000-0000-7000-8000-000000000002", "media": "video", "start": 2000, "end": 4000, "volume": 0.5,
			 "transition": {"kind": "wipe", "duration": 1000}},
			{"id": "c3", "type": "clip", "resource_id": "01a30000-0000-7000-8000-000000000003", "media": "image", "start": 5000, "end": 6000,
			 "transition": {"kind": "fade", "duration": 500}}
		]},
		{"id": "music", "kind": "audio", "name": "Music", "items": [
			{"id": "m1", "type": "clip", "resource_id": "01a30000-0000-7000-8000-000000000004", "media": "audio", "start": 1000, "end": 4000, "fade_in": 500, "fade_out": 500}
		]}
	]}`)
	job := Job{
		Width: 320, Height: 180, FPS: 30, Duration: 6000, Document: doc,
		Sources: map[string]Source{
			"01a30000-0000-7000-8000-000000000001": {Path: "sources/red", HasAudio: true},
			"01a30000-0000-7000-8000-000000000002": {Path: "sources/blue", HasAudio: true},
			"01a30000-0000-7000-8000-000000000003": {Path: "sources/green"},
			"01a30000-0000-7000-8000-000000000004": {Path: "sources/tone", HasAudio: true},
		},
		Fonts: fonts(t), Dir: dir, Output: "out.mp4",
	}
	var reports []int64
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := r.Render(ctx, job, func(done int64) { reports = append(reports, done) }); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out.mp4")
	d, streams := probeDuration(t, out)
	if d < 5.9 || d > 6.1 {
		t.Errorf("duration = %v, want 6 s", d)
	}
	if streams != "video 320x180, audio" {
		t.Errorf("streams = %q", streams)
	}

	checks := []struct {
		at   time.Duration
		x, y int
		want rgb
	}{
		{at: 200 * time.Millisecond, x: 160, y: 90, want: red},
		{at: 1000 * time.Millisecond, x: 80, y: 45, want: white}, // the text box
		{at: 1000 * time.Millisecond, x: 300, y: 170, want: red},
		{at: 2500 * time.Millisecond, x: 20, y: 90, want: blue}, // wiped in on the left
		{at: 2500 * time.Millisecond, x: 300, y: 90, want: red}, // red's last frame on the right
		{at: 3500 * time.Millisecond, x: 300, y: 90, want: blue},
		{at: 4500 * time.Millisecond, x: 160, y: 90, want: black},
		{at: 5800 * time.Millisecond, x: 160, y: 90, want: green},
		{at: 5800 * time.Millisecond, x: 20, y: 90, want: black}, // the square still is letterboxed
	}
	for _, c := range checks {
		img := frameAt(t, out, c.at)
		if got := colorAt(img, c.x, c.y); !near(got, c.want) {
			t.Errorf("at %v (%d,%d) = %v, want %v", c.at, c.x, c.y, got, c.want)
		}
	}
	if len(reports) == 0 {
		t.Log("no progress reported (the render was quicker than the report interval)")
	}
}

// A timeline of texts alone needs no input file. A fading text fades with
// its box.
func TestRenderTextsOnly(t *testing.T) {
	r := needFFmpeg(t)
	dir := t.TempDir()
	doc := parse(t, `{"tracks": [{"id": "t", "kind": "text", "name": "T", "items": [
		{"id": "t1", "type": "text", "start": 0, "end": 2000, "text": "Hello", "x": 0.5, "y": 0.5,
		 "size": 40, "color": "#ffffff", "background": "#ffffff", "fade_in": 1000}
	]}]}`)
	job := Job{Width: 320, Height: 180, FPS: 30, Duration: 2000, Document: doc, Fonts: fonts(t), Dir: dir, Output: "out.mp4"}
	if err := r.Render(context.Background(), job, nil); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out.mp4")
	if d, streams := probeDuration(t, out); d < 1.9 || d > 2.1 || streams != "video 320x180, audio" {
		t.Fatalf("duration %v, streams %q", d, streams)
	}
	half := colorAt(frameAt(t, out, 500*time.Millisecond), 160, 90)
	if !near(half, rgb{128, 128, 128}) {
		t.Errorf("box half way through the fade = %v, want gray", half)
	}
	if got := colorAt(frameAt(t, out, 1500*time.Millisecond), 160, 90); !near(got, white) {
		t.Errorf("box after the fade = %v, want white", got)
	}
}

// Cancelling the context stops FFmpeg.
func TestRenderCancel(t *testing.T) {
	r := needFFmpeg(t)
	dir := t.TempDir()
	doc := parse(t, `{"tracks": [{"id": "t", "kind": "text", "name": "T", "items": [
		{"id": "t1", "type": "text", "start": 0, "end": 600000, "text": "Long", "x": 0.5, "y": 0.5, "size": 40, "color": "#ffffff"}
	]}]}`)
	ctx, cancel := context.WithCancel(context.Background())
	job := Job{Width: 1280, Height: 720, FPS: 30, Duration: 600000, Document: doc, Fonts: fonts(t), Dir: dir, Output: "out.mp4"}
	done := make(chan error, 1)
	go func() { done <- r.Render(ctx, job, func(int64) { cancel() }) }()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("FFmpeg did not stop")
	}
}
