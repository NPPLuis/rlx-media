// Package render turns a checked timeline into an MP4 file with FFmpeg.
//
// Command builds the FFmpeg arguments: every clip is an input of its own,
// trimmed at the input so FFmpeg seeks instead of decoding from the start.
// Each video track becomes one transparent stream the size of the frame,
// built from its clips and the gaps between them, and the tracks are laid
// over a black frame from the last to the first, so earlier tracks are on
// top, the way the editor's preview draws them. Texts are drawn with
// drawtext at their track's place in that order. The sound of every clip is
// delayed to its start and mixed over silence as long as the video.
//
// The sources come from the brands service, which probed them on upload,
// but they are still files people uploaded. FFmpeg therefore only opens
// local files, and only with the demuxers of common media formats.
package render

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/timeline"
)

// demuxers are the input formats FFmpeg may open. They match what the brands
// service accepts as media.
var demuxers = strings.Join([]string{
	"mov,mp4,m4a,3gp,3g2,mj2",
	"matroska,webm",
	"avi", "flv", "mpegts", "mpeg", "asf", "ogg",
	"mp3", "wav", "w64", "flac", "aac", "aiff", "caf",
	"png_pipe", "jpeg_pipe", "webp_pipe", "gif", "bmp_pipe", "tiff_pipe",
	// The filter graph's own sources (color, anullsrc) need no demuxer.
}, ",")

// Source is a file a clip uses, on local disk.
type Source struct {
	// Path is relative to Job.Dir or absolute.
	Path     string
	HasAudio bool
}

// Fonts are the font files texts are drawn with, by weight.
type Fonts struct {
	Regular  string // weight 400
	SemiBold string // weight 600
}

// Job is one render.
type Job struct {
	Width, Height, FPS int
	// Duration is the length of the video in milliseconds.
	Duration int64
	Document *timeline.Document
	// Sources holds a file for every resource_id the clips use.
	Sources map[string]Source
	Fonts   Fonts
	// Dir is the working directory: FFmpeg runs there and the texts are
	// written there.
	Dir string
	// Output is the MP4 file to write, relative to Dir or absolute.
	Output string
}

// ErrNothingToRender means the timeline has no length.
var ErrNothingToRender = errors.New("the timeline is empty")

// Plan is a prepared FFmpeg run: its arguments and the text files drawtext
// reads, which must be written to Job.Dir first.
type Plan struct {
	Args  []string
	Texts map[string]string // file name in Job.Dir → its contents
}

// Command plans the FFmpeg run for job.
func Command(job Job) (*Plan, error) {
	if job.Duration <= 0 {
		return nil, ErrNothingToRender
	}
	for _, font := range []string{job.Fonts.Regular, job.Fonts.SemiBold} {
		if font == "" || strings.Contains(font, "'") {
			return nil, fmt.Errorf("font path %q is empty or holds a single quote", font)
		}
	}
	b := &builder{job: job, plan: &Plan{Texts: map[string]string{}}}
	if err := b.build(); err != nil {
		return nil, err
	}
	return b.plan, nil
}

type builder struct {
	job    Job
	plan   *Plan
	inputs []string // input arguments
	n      int      // inputs so far
	graph  []string // filter chains
	labels int
	sounds []string // labels of the delayed sounds
}

func (b *builder) label(prefix string) string {
	b.labels++
	return fmt.Sprintf("%s%d", prefix, b.labels)
}

func (b *builder) build() error {
	j := b.job
	b.graph = append(b.graph, fmt.Sprintf("color=c=black:s=%dx%d:r=%d:d=%s,format=yuv420p[base]", j.Width, j.Height, j.FPS, seconds(j.Duration)))
	current := "base"

	// Last track first: earlier tracks are drawn above later ones.
	for i := len(j.Document.Tracks) - 1; i >= 0; i-- {
		track := j.Document.Tracks[i]
		switch track.Kind {
		case timeline.KindVideo:
			if track.Hidden {
				// The preview neither shows nor plays a hidden track.
				continue
			}
			stream, err := b.videoTrack(track)
			if err != nil {
				return err
			}
			if stream == "" {
				continue
			}
			next := b.label("v")
			b.graph = append(b.graph, fmt.Sprintf("[%s][%s]overlay=eof_action=pass:format=auto[%s]", current, stream, next))
			current = next
		case timeline.KindText:
			if track.Hidden {
				continue
			}
			for _, item := range sortedItems(track.Items) {
				next, err := b.text(current, item)
				if err != nil {
					return err
				}
				current = next
			}
		case timeline.KindAudio:
			if track.Muted {
				continue
			}
			for _, item := range sortedItems(track.Items) {
				if err := b.audioClip(item); err != nil {
					return err
				}
			}
		}
	}
	b.graph = append(b.graph, fmt.Sprintf("[%s]format=yuv420p[vout]", current))
	b.mixSound()

	args := []string{"-hide_banner", "-nostdin", "-v", "error", "-y"}
	args = append(args, b.inputs...)
	args = append(args,
		"-filter_complex", strings.Join(b.graph, ";"),
		"-map", "[vout]", "-map", "[aout]",
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "20", "-pix_fmt", "yuv420p", "-r", strconv.Itoa(j.FPS),
		"-c:a", "aac", "-b:a", "192k", "-ar", "48000",
		"-movflags", "+faststart",
		"-t", seconds(j.Duration),
		"-progress", "pipe:1", "-nostats",
		"-f", "mp4", j.Output,
	)
	b.plan.Args = args
	return nil
}

// input adds a source file as an input, trimmed to [offset, offset+length)
// at the input, and returns its index.
func (b *builder) input(path string, offset, length int64, image bool) int {
	args := []string{"-protocol_whitelist", "file", "-format_whitelist", demuxers}
	if !image {
		// An image is one frame; the clip's chain holds it for the length.
		if offset > 0 {
			args = append(args, "-ss", seconds(offset))
		}
		args = append(args, "-t", seconds(length))
	}
	args = append(args, "-i", "file:"+path)
	b.inputs = append(b.inputs, args...)
	b.n++
	return b.n - 1
}

func (b *builder) source(item timeline.Item) (Source, error) {
	src, ok := b.job.Sources[item.ResourceID]
	if !ok {
		return Source{}, fmt.Errorf("no source file for %s", item.ResourceID)
	}
	return src, nil
}

// segment is a run of a video track's stream: a clip, a gap, or clips
// joined by transitions.
type segment struct {
	label string
	end   int64 // timeline time where it ends
	clip  bool  // false for a gap
}

// videoTrack builds the track's transparent stream and returns its label, or
// "" for a track without clips.
func (b *builder) videoTrack(track timeline.Track) (string, error) {
	j := b.job
	items := sortedItems(track.Items)
	if len(items) == 0 {
		return "", nil
	}
	var segments []segment
	cursor := int64(0)
	for _, item := range items {
		if item.Type != timeline.TypeClip {
			continue
		}
		src, err := b.source(item)
		if err != nil {
			return "", err
		}
		length := item.End - item.Start
		if item.Start > cursor {
			gap := b.label("g")
			b.graph = append(b.graph, fmt.Sprintf("color=c=black@0:s=%dx%d:r=%d:d=%s,format=rgba,setsar=1[%s]", j.Width, j.Height, j.FPS, seconds(item.Start-cursor), gap))
			segments = append(segments, segment{label: gap, end: item.Start})
		}

		image := item.Media == timeline.MediaImage
		in := b.input(src.Path, item.Offset, length, image)
		clip := b.label("c")
		chain := fmt.Sprintf("[%d:v]fps=%d,scale=%d:%d:force_original_aspect_ratio=decrease,setsar=1,format=rgba,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:color=black@0,tpad=stop_mode=clone:stop_duration=%s,trim=duration=%s,setpts=PTS-STARTPTS",
			in, j.FPS, j.Width, j.Height, j.Width, j.Height, seconds(length), seconds(length))

		var tr *timeline.Transition
		if item.Transition != nil {
			tr = item.Transition
		}
		previous := len(segments) > 0 && segments[len(segments)-1].clip && segments[len(segments)-1].end == item.Start
		if tr != nil && (tr.Kind == timeline.TransitionFade || !previous) {
			// A fade comes in from what is below the track. The other kinds
			// need the clip before; without one, a fade is the closest look.
			chain += fmt.Sprintf(",fade=t=in:st=0:d=%s:alpha=1", seconds(tr.Duration))
			tr = nil
		}
		b.graph = append(b.graph, chain+"["+clip+"]")

		if !image && src.HasAudio && !track.Muted && volume(item) > 0 {
			b.sound(in, item, false)
		}

		if tr == nil {
			segments = append(segments, segment{label: clip, end: item.End, clip: true})
			cursor = item.End
			continue
		}
		// The clip before holds its last frame while this one comes in over
		// it, as the editor draws it.
		last := segments[len(segments)-1]
		held, joined := b.label("h"), b.label("x")
		lastLength := last.end - segmentsStart(segments)
		b.graph = append(b.graph,
			fmt.Sprintf("[%s]tpad=stop_mode=clone:stop_duration=%s[%s]", last.label, seconds(tr.Duration), held),
			fmt.Sprintf("[%s][%s]xfade=transition=%s:duration=%s:offset=%s[%s]", held, clip, xfadeKind(tr.Kind), seconds(tr.Duration), seconds(lastLength), joined),
		)
		segments[len(segments)-1] = segment{label: joined, end: item.End, clip: true}
		cursor = item.End
	}
	if len(segments) == 1 {
		return segments[0].label, nil
	}
	out := b.label("t")
	var labels strings.Builder
	for _, s := range segments {
		labels.WriteString("[" + s.label + "]")
	}
	b.graph = append(b.graph, fmt.Sprintf("%sconcat=n=%d:v=1:a=0[%s]", labels.String(), len(segments), out))
	return out, nil
}

// segmentsStart is where the last segment begins: the end of the one before
// it, or 0.
func segmentsStart(segments []segment) int64 {
	if len(segments) < 2 {
		return 0
	}
	return segments[len(segments)-2].end
}

// xfadeKind maps a transition to FFmpeg's xfade. FFmpeg's fade is a cross
// fade, which is what a dissolve over the held frame looks like; wiperight
// uncovers the new clip from the left; slideleft pushes the old one out to
// the left.
func xfadeKind(kind string) string {
	switch kind {
	case timeline.TransitionWipe:
		return "wiperight"
	case timeline.TransitionSlide:
		return "slideleft"
	}
	return "fade"
}

// audioClip adds a clip of an audio track.
func (b *builder) audioClip(item timeline.Item) error {
	if item.Type != timeline.TypeClip || volume(item) == 0 {
		return nil
	}
	src, err := b.source(item)
	if err != nil {
		return err
	}
	if !src.HasAudio {
		return nil
	}
	in := b.input(src.Path, item.Offset, item.End-item.Start, false)
	b.sound(in, item, true)
	return nil
}

// sound delays the input's sound to the clip's start, at its volume and,
// on audio tracks, with its fades.
func (b *builder) sound(in int, item timeline.Item, fades bool) {
	length := item.End - item.Start
	chain := fmt.Sprintf("[%d:a]aresample=48000,aformat=sample_fmts=fltp:channel_layouts=stereo,apad,atrim=duration=%s", in, seconds(length))
	if v := volume(item); v != 1 {
		chain += ",volume=" + strconv.FormatFloat(v, 'f', -1, 64)
	}
	if fades && item.FadeIn > 0 {
		chain += fmt.Sprintf(",afade=t=in:st=0:d=%s", seconds(item.FadeIn))
	}
	if fades && item.FadeOut > 0 {
		chain += fmt.Sprintf(",afade=t=out:st=%s:d=%s", seconds(length-item.FadeOut), seconds(item.FadeOut))
	}
	if item.Start > 0 {
		chain += fmt.Sprintf(",adelay=delays=%d:all=1", item.Start)
	}
	label := b.label("a")
	b.graph = append(b.graph, chain+"["+label+"]")
	b.sounds = append(b.sounds, label)
}

// mixSound mixes every sound over silence as long as the video, so the file
// always has a sound track of the right length.
func (b *builder) mixSound() {
	silence := fmt.Sprintf("anullsrc=r=48000:cl=stereo,atrim=duration=%s,aformat=sample_fmts=fltp:channel_layouts=stereo", seconds(b.job.Duration))
	if len(b.sounds) == 0 {
		b.graph = append(b.graph, silence+"[aout]")
		return
	}
	b.graph = append(b.graph, silence+"[silence]")
	var labels strings.Builder
	labels.WriteString("[silence]")
	for _, s := range b.sounds {
		labels.WriteString("[" + s + "]")
	}
	// normalize=0 keeps every clip at its own volume instead of dividing by
	// the number of inputs.
	b.graph = append(b.graph, fmt.Sprintf("%samix=inputs=%d:duration=first:dropout_transition=0:normalize=0[aout]", labels.String(), len(b.sounds)+1))
}

// text draws a text item over the stream labelled current and returns the
// label of the result.
func (b *builder) text(current string, item timeline.Item) (string, error) {
	filter, err := b.drawText(item)
	if err != nil {
		return "", err
	}
	next := b.label("v")
	if item.FadeIn == 0 && item.FadeOut == 0 {
		b.graph = append(b.graph, fmt.Sprintf("[%s]%s:enable='between(t,%s,%s)'[%s]", current, filter, seconds(item.Start), seconds(item.End), next))
		return next, nil
	}
	// drawtext's alpha leaves the box opaque, so a fading text is drawn on
	// a transparent layer of its own, faded as a whole and laid over the
	// picture from its start.
	j := b.job
	length := item.End - item.Start
	layer := b.label("l")
	chain := fmt.Sprintf("color=c=black@0:s=%dx%d:r=%d:d=%s,format=rgba,%s", j.Width, j.Height, j.FPS, seconds(length), filter)
	if item.FadeIn > 0 {
		chain += fmt.Sprintf(",fade=t=in:st=0:d=%s:alpha=1", seconds(item.FadeIn))
	}
	if item.FadeOut > 0 {
		chain += fmt.Sprintf(",fade=t=out:st=%s:d=%s:alpha=1", seconds(length-item.FadeOut), seconds(item.FadeOut))
	}
	if item.Start > 0 {
		chain += fmt.Sprintf(",tpad=start_duration=%s:color=black@0", seconds(item.Start))
	}
	b.graph = append(b.graph,
		chain+"["+layer+"]",
		fmt.Sprintf("[%s][%s]overlay=eof_action=pass:format=auto[%s]", current, layer, next),
	)
	return next, nil
}

// drawText returns the drawtext filter for a text item, without its timing. The words go through
// a file, so nothing in them is read as filter syntax, and expansion is off,
// so "%{...}" stays as typed.
func (b *builder) drawText(item timeline.Item) (string, error) {
	if item.X == nil || item.Y == nil {
		return "", fmt.Errorf("text %s has no position", item.ID)
	}
	name := fmt.Sprintf("text-%d.txt", len(b.plan.Texts)+1)
	b.plan.Texts[name] = item.Text
	font := b.job.Fonts.Regular
	if item.Weight == 600 {
		font = b.job.Fonts.SemiBold
	}
	align := item.Align
	if align == "" {
		align = "center"
	}
	size := item.Size
	opts := []string{
		"fontfile=" + quote(font),
		"textfile=" + quote(name),
		"expansion=none",
		fmt.Sprintf("fontsize=%d", size),
		"fontcolor=" + hexColor(item.Color),
		"text_align=" + align,
		// Line boxes of the font's height, as the preview's lines are.
		"y_align=font",
		fmt.Sprintf("line_spacing=%d", lineSpacing(size)),
		// x and y are the centre of the text, as in the preview.
		fmt.Sprintf("x='%s*w-text_w/2'", fraction(*item.X)),
		fmt.Sprintf("y='%s*h-text_h/2'", fraction(*item.Y)),
	}
	if item.Background != "" {
		// The preview pads the box by 0.15 of the size above and below and
		// 0.3 at the sides.
		v, h := round(0.15*float64(size)), round(0.3*float64(size))
		opts = append(opts, "box=1", "boxcolor="+hexColor(item.Background), fmt.Sprintf("boxborderw=%d|%d|%d|%d", v, h, v, h))
	}
	return "drawtext=" + strings.Join(opts, ":"), nil
}

// lineSpacing adds the room that makes a line 1.25 times the font size, as
// the preview's leading does. Geist's own line is 1.2 times the size.
func lineSpacing(size int64) int {
	return round(0.05 * float64(size))
}

func volume(item timeline.Item) float64 {
	if item.Volume == nil {
		return 1
	}
	return *item.Volume
}

func sortedItems(items []timeline.Item) []timeline.Item {
	out := append([]timeline.Item(nil), items...)
	sort.SliceStable(out, func(i, k int) bool { return out[i].Start < out[k].Start })
	return out
}

// seconds writes milliseconds as seconds for FFmpeg.
func seconds(ms int64) string {
	return strconv.FormatFloat(float64(ms)/1000, 'f', 3, 64)
}

func fraction(v float64) string {
	return strconv.FormatFloat(v, 'f', 4, 64)
}

func round(v float64) int {
	return int(v + 0.5)
}

// hexColor turns "#rrggbb" into FFmpeg's "0xrrggbb".
func hexColor(c string) string {
	return "0x" + strings.TrimPrefix(c, "#")
}

// quote escapes a file path for a filter option. The single quotes keep the
// filter graph from splitting it; inside them, the option parser still reads
// backslashes and colons, so those are escaped. A path with a single quote
// cannot be written this way and is refused by Command.
func quote(v string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, ":", `\:`).Replace(v) + "'"
}

// Renderer runs FFmpeg.
type Renderer struct {
	ffmpeg string
}

// New finds FFmpeg, by name on the PATH or by path.
func New(ffmpeg string) (*Renderer, error) {
	path, err := exec.LookPath(ffmpeg)
	if err != nil {
		return nil, fmt.Errorf("ffmpeg not found (FFMPEG_PATH=%q): %w", ffmpeg, err)
	}
	return &Renderer{ffmpeg: path}, nil
}

// Render writes job.Output and reports how far it got, in milliseconds of
// the video, as FFmpeg goes. Cancelling ctx stops FFmpeg.
func (r *Renderer) Render(ctx context.Context, job Job, progress func(done int64)) error {
	plan, err := Command(job)
	if err != nil {
		return err
	}
	for name, text := range plan.Texts {
		if err := os.WriteFile(filepath.Join(job.Dir, name), []byte(text), 0o600); err != nil {
			return err
		}
	}
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, r.ffmpeg, plan.Args...)
	cmd.Dir = job.Dir
	cmd.Stderr = &tail{buf: &stderr, keep: 16 << 10}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	readProgress(stdout, progress)
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("ffmpeg: %w: %s", err, lastLines(stderr.String(), 5))
	}
	return nil
}

// readProgress reads FFmpeg's -progress output until it closes.
func readProgress(r io.Reader, progress func(done int64)) {
	scanner := bufio.NewScanner(r)
	last := time.Time{}
	for scanner.Scan() {
		key, value, ok := strings.Cut(scanner.Text(), "=")
		// out_time_us is in microseconds; out_time_ms is too, despite its name.
		if !ok || key != "out_time_us" || progress == nil {
			continue
		}
		us, err := strconv.ParseInt(value, 10, 64)
		if err != nil || us < 0 {
			continue
		}
		if now := time.Now(); now.Sub(last) >= 500*time.Millisecond {
			last = now
			progress(us / 1000)
		}
	}
	_, _ = io.Copy(io.Discard, r)
}

// tail keeps the last bytes written to it, where FFmpeg puts its error.
type tail struct {
	buf  *bytes.Buffer
	keep int
}

func (t *tail) Write(p []byte) (int, error) {
	t.buf.Write(p)
	if over := t.buf.Len() - t.keep; over > 0 {
		t.buf.Next(over)
	}
	return len(p), nil
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " | ")
}
