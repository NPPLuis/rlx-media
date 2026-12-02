package timeline

import (
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"
)

func p[T any](v T) *T { return &v }

// Files of a brand, as the service would hand them to CheckSources.
var (
	movie   = uuid.MustParse("01a22700-0000-7000-8000-000000000001") // 10 s, picture and sound
	silent  = uuid.MustParse("01a22700-0000-7000-8000-000000000002") // 8 s, picture only
	voice   = uuid.MustParse("01a22700-0000-7000-8000-000000000003") // a video file holding only sound, 5 s
	song    = uuid.MustParse("01a22700-0000-7000-8000-000000000004") // 30 s
	logo    = uuid.MustParse("01a22700-0000-7000-8000-000000000005")
	old     = uuid.MustParse("01a22700-0000-7000-8000-000000000006") // a video uploaded before probing
	broken  = uuid.MustParse("01a22700-0000-7000-8000-000000000007") // an image FFprobe could not read
	unknown = uuid.MustParse("01a22700-0000-7000-8000-000000000008") // not in the brand

	sources = map[uuid.UUID]Source{
		movie:  {Kind: MediaVideo, DurationMS: p[int64](10000), Width: p(1920), Height: p(1080), HasVideo: p(true), HasAudio: p(true)},
		silent: {Kind: MediaVideo, DurationMS: p[int64](8000), Width: p(1080), Height: p(1920), HasVideo: p(true), HasAudio: p(false)},
		voice:  {Kind: MediaVideo, DurationMS: p[int64](5000), HasVideo: p(false), HasAudio: p(true)},
		song:   {Kind: MediaAudio, DurationMS: p[int64](30000), HasVideo: p(false), HasAudio: p(true)},
		logo:   {Kind: MediaImage, Width: p(512), Height: p(512)},
		old:    {Kind: MediaVideo},
		broken: {Kind: MediaImage},
	}
)

func use(id uuid.UUID, media string, start, end int, extra string) string {
	s := fmt.Sprintf(`{"id":"c%d","type":"clip","resource_id":%q,"media":%q,"start":%d,"end":%d`, start, id, media, start, end)
	if extra != "" {
		s += "," + extra
	}
	return s + "}"
}

func TestCheckSources(t *testing.T) {
	const first = "document.tracks[0].items[0]"
	tests := []struct {
		name string
		doc  string
		want Errors
	}{
		{"no clips", doc(KindText, text("t", 0, 1000, "")), nil},
		{"video within its file", doc(KindVideo, use(movie, MediaVideo, 0, 6000, `"offset":4000`)), nil},
		{"video to its very end", doc(KindVideo, use(movie, MediaVideo, 2000, 12000, "")), nil},
		{"image of any length", doc(KindVideo, use(logo, MediaImage, 0, 60000, "")), nil},
		{"song on an audio track", doc(KindAudio, use(song, MediaAudio, 0, 30000, "")), nil},
		{"sound of a video", doc(KindAudio, use(movie, MediaVideo, 0, 10000, "")), nil},
		{"video file holding only sound, as sound", doc(KindAudio, use(voice, MediaVideo, 0, 5000, "")), nil},
		{"silent video as picture", doc(KindVideo, use(silent, MediaVideo, 0, 8000, "")), nil},
		{"file not in the brand", doc(KindVideo, use(unknown, MediaVideo, 0, 1000, "")),
			Errors{first + ".resource_id": "must be a video, audio or image file of the brand's media library"}},
		{"image used as video", doc(KindVideo, use(logo, MediaVideo, 0, 1000, "")),
			Errors{first + ".media": "must be image: the file is an image"}},
		{"video used as image", doc(KindVideo, use(movie, MediaImage, 0, 1000, "")),
			Errors{first + ".media": "must be video: the file is a video"}},
		{"song used as video sound", doc(KindAudio, use(song, MediaVideo, 0, 1000, "")),
			Errors{first + ".media": "must be audio: the file is an audio file"}},
		{"runs past the end", doc(KindVideo, use(movie, MediaVideo, 0, 6000, `"offset":4001`)),
			Errors{first + ".end": "goes past the end of the file: offset plus length must be at most 10000"}},
		{"longer than the song", doc(KindAudio, use(song, MediaAudio, 1000, 31001, "")),
			Errors{first + ".end": "goes past the end of the file: offset plus length must be at most 30000"}},
		{"silent video as sound", doc(KindAudio, use(silent, MediaVideo, 0, 1000, "")),
			Errors{first + ".resource_id": "the video has no sound"}},
		{"sound-only video as picture", doc(KindVideo, use(voice, MediaVideo, 0, 1000, "")),
			Errors{first + ".resource_id": "the video has no picture"}},
		{"unprobed video", doc(KindVideo, use(old, MediaVideo, 0, 1000, "")),
			Errors{first + ".resource_id": "the file has no known length; upload it again"}},
		{"unreadable image", doc(KindVideo, use(broken, MediaImage, 0, 1000, "")),
			Errors{first + ".resource_id": "the image could not be read; upload it again"}},
		{"every clip is checked", doc(KindVideo, use(movie, MediaVideo, 0, 1000, ""), use(unknown, MediaVideo, 1000, 2000, ""), use(logo, MediaVideo, 2000, 3000, "")),
			Errors{
				"document.tracks[0].items[1].resource_id": "must be a video, audio or image file of the brand's media library",
				"document.tracks[0].items[2].media":       "must be image: the file is an image",
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, _, errs := Parse([]byte(tt.doc))
			if errs != nil {
				t.Fatalf("the test document breaks the timeline rules: %v", errs)
			}
			got := CheckSources(parsed, sources)
			if len(got) != len(tt.want) {
				t.Fatalf("errors = %v, want %v", got, tt.want)
			}
			for k, v := range tt.want {
				if got[k] != v {
					t.Fatalf("errors[%q] = %q, want %q (all: %v)", k, got[k], v, got)
				}
			}
		})
	}
}

func TestResourceIDs(t *testing.T) {
	raw := fmt.Sprintf(`{"tracks":[%s,%s,%s]}`,
		`{"id":"titles","kind":"text","name":"Titles","items":[`+text("t", 0, 1000, "")+`]}`,
		`{"id":"main","kind":"video","name":"Main","items":[`+use(movie, MediaVideo, 0, 1000, "")+`,`+use(logo, MediaImage, 1000, 2000, "")+`,`+use(movie, MediaVideo, 2000, 3000, "")+`]}`,
		`{"id":"music","kind":"audio","name":"Music","items":[`+use(song, MediaAudio, 1, 3000, "")+`]}`,
	)
	parsed, _, errs := Parse([]byte(raw))
	if errs != nil {
		t.Fatal(errs)
	}
	if got, want := ResourceIDs(parsed), []uuid.UUID{movie, logo, song}; !slices.Equal(got, want) {
		t.Fatalf("ids = %v, want %v", got, want)
	}
	if got := ResourceIDs(&Document{}); len(got) != 0 {
		t.Fatalf("empty timeline ids = %v", got)
	}
}
