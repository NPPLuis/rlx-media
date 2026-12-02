// Package media reads what is inside uploaded video, audio and image files
// with FFprobe and draws video thumbnails with FFmpeg.
//
// Uploads are untrusted, so both tools only read local files and only with
// the demuxers of common media formats. That keeps a playlist or a concat
// script from making the tools open other files or network addresses.
package media

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// demuxers are the input formats the tools may open. A name with commas is
// one FFmpeg demuxer that answers to several names.
var demuxers = strings.Join([]string{
	"mov,mp4,m4a,3gp,3g2,mj2",
	"matroska,webm",
	"avi", "flv", "mpegts", "mpeg", "asf", "ogg",
	"mp3", "wav", "w64", "flac", "aac", "aiff", "caf",
	"png_pipe", "jpeg_pipe", "webp_pipe", "gif", "bmp_pipe", "tiff_pipe",
}, ",")

// ErrUnreadable means FFprobe could not read the file as media.
var ErrUnreadable = errors.New("the file is not media FFprobe can read")

// Info is what a file holds. Duration is zero for a still image.
type Info struct {
	Duration time.Duration
	// Width and Height are the displayed size of the first picture stream,
	// with rotation applied; zero when there is none.
	Width    int
	Height   int
	HasVideo bool
	HasAudio bool
}

// Tools runs FFprobe and FFmpeg.
type Tools struct {
	ffprobe string
	ffmpeg  string
	timeout time.Duration
}

// New finds both programs, by name on the PATH or by path, and fails when
// either is missing.
func New(ffprobe, ffmpeg string, timeout time.Duration) (*Tools, error) {
	probePath, err := exec.LookPath(ffprobe)
	if err != nil {
		return nil, fmt.Errorf("ffprobe not found (FFPROBE_PATH=%q): %w", ffprobe, err)
	}
	mpegPath, err := exec.LookPath(ffmpeg)
	if err != nil {
		return nil, fmt.Errorf("ffmpeg not found (FFMPEG_PATH=%q): %w", ffmpeg, err)
	}
	return &Tools{ffprobe: probePath, ffmpeg: mpegPath, timeout: timeout}, nil
}

// Probe reads the streams and the duration of the file at path.
func (t *Tools) Probe(ctx context.Context, path string) (*Info, error) {
	ctx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, t.ffprobe,
		"-v", "error",
		"-protocol_whitelist", "file",
		"-format_whitelist", demuxers,
		"-show_format", "-show_streams",
		"-of", "json",
		"file:"+path,
	)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("ffprobe: %w", ctx.Err())
		}
		return nil, fmt.Errorf("%w: %s", ErrUnreadable, firstLine(stderr.String()))
	}
	return Parse(stdout.Bytes())
}

// ThumbnailWidth is the largest width of a thumbnail; smaller videos keep
// their size.
const ThumbnailWidth = 320

// Thumbnail returns one JPEG frame of the video at path, taken at the given
// time, at most ThumbnailWidth pixels wide.
func (t *Tools) Thumbnail(ctx context.Context, path string, at time.Duration) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, t.ffmpeg,
		"-v", "error", "-nostdin",
		"-protocol_whitelist", "file",
		"-format_whitelist", demuxers,
		"-ss", strconv.FormatFloat(at.Seconds(), 'f', 3, 64),
		"-i", "file:"+path,
		"-frames:v", "1",
		"-vf", fmt.Sprintf("scale='min(%d,iw)':-2", ThumbnailWidth),
		"-f", "image2pipe", "-c:v", "mjpeg", "-q:v", "4",
		"pipe:1",
	)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("ffmpeg: %w", ctx.Err())
		}
		return nil, fmt.Errorf("ffmpeg: %w: %s", err, firstLine(stderr.String()))
	}
	if stdout.Len() == 0 {
		return nil, errors.New("ffmpeg wrote no frame")
	}
	return stdout.Bytes(), nil
}

// ThumbnailAt picks the moment for a thumbnail: one second in, or the middle
// of a shorter video, so a fade from black does not give a black picture.
func ThumbnailAt(duration time.Duration) time.Duration {
	if duration <= 0 {
		return 0
	}
	return min(time.Second, duration/2)
}

type probeOutput struct {
	Streams []struct {
		CodecType   string `json:"codec_type"`
		Width       int    `json:"width"`
		Height      int    `json:"height"`
		Duration    string `json:"duration"`
		Disposition struct {
			AttachedPic int `json:"attached_pic"`
		} `json:"disposition"`
		Tags struct {
			Rotate string `json:"rotate"`
		} `json:"tags"`
		SideData []struct {
			Rotation *float64 `json:"rotation"`
		} `json:"side_data_list"`
	} `json:"streams"`
	Format *struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

// Parse reads the JSON that FFprobe prints with -show_format -show_streams.
func Parse(raw []byte) (*Info, error) {
	var out probeOutput
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreadable, err)
	}
	if out.Format == nil || len(out.Streams) == 0 {
		return nil, fmt.Errorf("%w: no streams", ErrUnreadable)
	}
	info := &Info{}
	var longest time.Duration
	for _, s := range out.Streams {
		if d, ok := seconds(s.Duration); ok {
			longest = max(longest, d)
		}
		switch s.CodecType {
		case "audio":
			info.HasAudio = true
		case "video":
			// Cover art in a music file is a picture, not a video.
			if s.Disposition.AttachedPic == 1 || s.Width <= 0 || s.Height <= 0 {
				continue
			}
			if !info.HasVideo {
				info.Width, info.Height = s.Width, s.Height
				if quarterTurn(rotation(s.Tags.Rotate, s.SideData)) {
					info.Width, info.Height = s.Height, s.Width
				}
			}
			info.HasVideo = true
		}
	}
	if d, ok := seconds(out.Format.Duration); ok {
		info.Duration = d
	} else {
		info.Duration = longest
	}
	return info, nil
}

// seconds parses a duration FFprobe prints as decimal seconds ("12.345000"),
// rounded to the millisecond.
func seconds(v string) (time.Duration, bool) {
	if v == "" || v == "N/A" {
		return 0, false
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || f < 0 || math.IsInf(f, 0) || math.IsNaN(f) || f > 1e7 {
		return 0, false
	}
	return time.Duration(math.Round(f*1000)) * time.Millisecond, true
}

// rotation returns the rotation of a stream in degrees, from the display
// matrix that newer FFprobe versions print or the rotate tag of older ones.
func rotation(tag string, sideData []struct {
	Rotation *float64 `json:"rotation"`
}) float64 {
	for _, sd := range sideData {
		if sd.Rotation != nil {
			return *sd.Rotation
		}
	}
	if f, err := strconv.ParseFloat(tag, 64); err == nil {
		return f
	}
	return 0
}

// quarterTurn reports whether a rotation swaps width and height.
func quarterTurn(degrees float64) bool {
	r := math.Mod(math.Abs(math.Round(degrees)), 180)
	return r == 90
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}
