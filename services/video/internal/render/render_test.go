package render

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/timeline"
)

const (
	fileA = "01a30000-0000-7000-8000-00000000000a"
	fileB = "01a30000-0000-7000-8000-00000000000b"
	still = "01a30000-0000-7000-8000-00000000000c"
	song  = "01a30000-0000-7000-8000-00000000000d"
)

func plan(t *testing.T, raw string) (*Plan, string) {
	t.Helper()
	doc, duration, problems := timeline.Parse([]byte(raw))
	if problems != nil {
		t.Fatalf("invalid timeline: %v", problems)
	}
	p, err := Command(Job{
		Width: 1080, Height: 1920, FPS: 30, Duration: duration, Document: doc,
		Sources: map[string]Source{
			fileA: {Path: "sources/" + fileA, HasAudio: true},
			fileB: {Path: "sources/" + fileB},
			still: {Path: "sources/" + still},
			song:  {Path: "sources/" + song, HasAudio: true},
		},
		Fonts: Fonts{Regular: "/fonts/Geist-Regular.ttf", SemiBold: "/fonts/Geist-SemiBold.ttf"},
		Dir:   "/tmp/x", Output: "output.mp4",
	})
	if err != nil {
		t.Fatal(err)
	}
	graph := ""
	for i, a := range p.Args {
		if a == "-filter_complex" {
			graph = p.Args[i+1]
		}
	}
	return p, graph
}

func clipJSON(id, file, media string, start, end int, extra string) string {
	return `{"id": "` + id + `", "type": "clip", "resource_id": "` + file + `", "media": "` + media + `", "start": ` +
		itoa(start) + `, "end": ` + itoa(end) + extra + `}`
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestCommand(t *testing.T) {
	tests := []struct {
		name   string
		doc    string
		inputs int
		has    []string
		hasNot []string
		texts  int
	}{
		{
			name:   "one clip with a gap before it",
			doc:    `{"tracks": [{"id": "v", "kind": "video", "name": "V", "items": [` + clipJSON("c1", fileA, "video", 1000, 3000, `, "offset": 500`) + `]}]}`,
			inputs: 1,
			has: []string{
				"color=c=black@0:s=1080x1920:r=30:d=1.000", // the gap
				"concat=n=2:v=1:a=0",
				"[0:a]aresample=48000", "adelay=delays=1000:all=1",
				"amix=inputs=2:duration=first",
				"overlay=eof_action=pass",
			},
		},
		{
			name: "a fade comes in over what is below",
			doc: `{"tracks": [{"id": "v", "kind": "video", "name": "V", "items": [` +
				clipJSON("c1", still, "image", 0, 2000, `, "transition": {"kind": "fade", "duration": 400}`) + `]}]}`,
			inputs: 1,
			has:    []string{"fade=t=in:st=0:d=0.400:alpha=1"},
			hasNot: []string{"xfade", "[0:a]", "concat"},
		},
		{
			name: "a wipe and a slide join their clips",
			doc: `{"tracks": [{"id": "v", "kind": "video", "name": "V", "items": [` +
				clipJSON("c1", fileA, "video", 0, 2000, "") + `,` +
				clipJSON("c2", fileB, "video", 2000, 4000, `, "transition": {"kind": "wipe", "duration": 500}`) + `,` +
				clipJSON("c3", fileA, "video", 4000, 5000, `, "offset": 2000, "transition": {"kind": "slide", "duration": 1000}`) + `]}]}`,
			inputs: 3,
			has: []string{
				"tpad=stop_mode=clone:stop_duration=0.500",
				"xfade=transition=wiperight:duration=0.500:offset=2.000",
				"xfade=transition=slideleft:duration=1.000:offset=4.000",
			},
			hasNot: []string{"concat"},
		},
		{
			name: "a fade after a gap",
			doc: `{"tracks": [{"id": "v", "kind": "video", "name": "V", "items": [` +
				clipJSON("c1", fileA, "video", 0, 1000, "") + `,` +
				clipJSON("c2", fileB, "video", 2000, 3000, `, "transition": {"kind": "fade", "duration": 500}`) + `]}]}`,
			inputs: 2,
			has:    []string{"fade=t=in:st=0:d=0.500:alpha=1", "concat=n=3"},
			hasNot: []string{"xfade"},
		},
		{
			name: "hidden tracks are left out and muted ones are silent",
			doc: `{"tracks": [
				{"id": "h", "kind": "video", "name": "H", "hidden": true, "items": [` + clipJSON("c1", fileA, "video", 0, 1000, "") + `]},
				{"id": "m", "kind": "video", "name": "M", "muted": true, "items": [` + clipJSON("c2", fileA, "video", 0, 1000, "") + `]},
				{"id": "a", "kind": "audio", "name": "A", "muted": true, "items": [` + clipJSON("s1", song, "audio", 0, 1000, "") + `]}
			]}`,
			inputs: 1,
			has:    []string{"anullsrc=r=48000:cl=stereo,atrim=duration=1.000,aformat=sample_fmts=fltp:channel_layouts=stereo[aout]"},
			hasNot: []string{"amix", ":a]"},
		},
		{
			name: "audio clips keep their volume and fades",
			doc: `{"tracks": [{"id": "a", "kind": "audio", "name": "A", "items": [` +
				clipJSON("s1", song, "audio", 500, 3500, `, "volume": 1.5, "fade_in": 1000, "fade_out": 500`) + `,` +
				clipJSON("s2", fileA, "video", 3500, 4000, `, "volume": 0`) + `]}]}`,
			inputs: 1,
			has: []string{
				"volume=1.5", "afade=t=in:st=0:d=1.000", "afade=t=out:st=2.500:d=0.500", "adelay=delays=500:all=1",
				"amix=inputs=2:duration=first:dropout_transition=0:normalize=0[aout]",
			},
		},
		{
			name: "texts are drawn in track order, fading ones on a layer",
			doc: `{"tracks": [
				{"id": "t", "kind": "text", "name": "T", "items": [
					{"id": "t1", "type": "text", "start": 0, "end": 1000, "text": "Top", "x": 0.5, "y": 0.1, "size": 80, "color": "#FFFFFF", "weight": 600},
					{"id": "t2", "type": "text", "start": 1000, "end": 2000, "text": "Fading", "x": 0.25, "y": 0.9, "size": 40, "color": "#112233",
					 "background": "#000000", "align": "right", "fade_in": 200, "fade_out": 300}
				]},
				{"id": "v", "kind": "video", "name": "V", "items": [` + clipJSON("c1", still, "image", 0, 2000, "") + `]}
			]}`,
			inputs: 1,
			texts:  2,
			has: []string{
				"fontfile='/fonts/Geist-SemiBold.ttf'", "textfile='text-1.txt'", "expansion=none", "fontcolor=0xFFFFFF",
				"text_align=center", "x='0.5000*w-text_w/2'", "enable='between(t,0.000,1.000)'",
				"fontfile='/fonts/Geist-Regular.ttf'", "text_align=right", "box=1:boxcolor=0x000000:boxborderw=6|12|6|12",
				"fade=t=in:st=0:d=0.200:alpha=1", "fade=t=out:st=0.700:d=0.300:alpha=1", "tpad=start_duration=1.000:color=black@0",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, graph := plan(t, tt.doc)
			inputs := 0
			for _, a := range p.Args {
				if a == "-i" {
					inputs++
				}
			}
			if inputs != tt.inputs {
				t.Errorf("inputs = %d, want %d", inputs, tt.inputs)
			}
			for _, want := range tt.has {
				if !strings.Contains(graph, want) {
					t.Errorf("graph lacks %q:\n%s", want, graph)
				}
			}
			for _, unwanted := range tt.hasNot {
				if strings.Contains(graph, unwanted) {
					t.Errorf("graph has %q:\n%s", unwanted, graph)
				}
			}
			if len(p.Texts) != tt.texts {
				t.Errorf("texts = %v, want %d", p.Texts, tt.texts)
			}
			if !strings.HasSuffix(graph, "[aout]") || !strings.Contains(graph, "[vout]") {
				t.Errorf("graph does not end in the outputs:\n%s", graph)
			}
		})
	}
}

func TestCommandInputs(t *testing.T) {
	p, _ := plan(t, `{"tracks": [{"id": "v", "kind": "video", "name": "V", "items": [`+
		clipJSON("c1", fileA, "video", 0, 2000, `, "offset": 1500`)+`,`+clipJSON("c2", still, "image", 2000, 3000, "")+`]}]}`)
	args := strings.Join(p.Args, " ")
	for _, want := range []string{
		"-protocol_whitelist file -format_whitelist mov,mp4",
		"-ss 1.500 -t 2.000 -i file:sources/" + fileA,
		// An image is one frame; no seeking or length.
		"matroska,webm,avi,flv,mpegts,mpeg,asf,ogg,mp3,wav,w64,flac,aac,aiff,caf,png_pipe,jpeg_pipe,webp_pipe,gif,bmp_pipe,tiff_pipe -i file:sources/" + still,
		"-c:v libx264", "-pix_fmt yuv420p", "-r 30", "-c:a aac", "-movflags +faststart", "-t 3.000", "-progress pipe:1",
		"-f mp4 output.mp4",
	} {
		if !strings.Contains(args, want) {
			t.Errorf("args lack %q:\n%s", want, args)
		}
	}
}

func TestCommandRefuses(t *testing.T) {
	doc, _, _ := timeline.Parse([]byte(`{"tracks": [{"id": "v", "kind": "video", "name": "V", "items": [` + clipJSON("c1", fileA, "video", 0, 1000, "") + `]}]}`))
	fonts := Fonts{Regular: "/f/r.ttf", SemiBold: "/f/s.ttf"}
	tests := []struct {
		name string
		job  Job
	}{
		{"empty timeline", Job{Width: 16, Height: 16, FPS: 30, Duration: 0, Document: &timeline.Document{}, Fonts: fonts}},
		{"missing source", Job{Width: 16, Height: 16, FPS: 30, Duration: 1000, Document: doc, Fonts: fonts}},
		{"quote in a font path", Job{Width: 16, Height: 16, FPS: 30, Duration: 1000, Document: doc,
			Sources: map[string]Source{fileA: {Path: "a"}}, Fonts: Fonts{Regular: "/it's/r.ttf", SemiBold: "/f/s.ttf"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Command(tt.job); err == nil {
				t.Fatal("Command accepted the job")
			}
		})
	}
	if _, err := Command(tests[0].job); !errors.Is(err, ErrNothingToRender) {
		t.Fatalf("empty timeline: %v", err)
	}
}

func TestQuote(t *testing.T) {
	tests := []struct{ in, want string }{
		{"/fonts/Geist-Regular.ttf", "'/fonts/Geist-Regular.ttf'"},
		{`C:\fonts\a.ttf`, `'C\:\\fonts\\a.ttf'`},
	}
	for _, tt := range tests {
		if got := quote(tt.in); got != tt.want {
			t.Errorf("quote(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestReadProgress(t *testing.T) {
	var got []int64
	readProgress(strings.NewReader("frame=1\nout_time_us=1500000\nout_time_us=N/A\nprogress=continue\n"), func(done int64) {
		got = append(got, done)
	})
	if len(got) != 1 || got[0] != 1500 {
		t.Fatalf("progress = %v, want [1500]", got)
	}
}
