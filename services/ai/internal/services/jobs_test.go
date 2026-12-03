package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/providers"
)

// stubVoice offers two voices and generates nothing.
type stubVoice struct{}

func (stubVoice) Voices() []string { return []string{"alloy", "coral"} }
func (stubVoice) Generate(context.Context, providers.Request, func(float64)) (*providers.Result, error) {
	return nil, errors.New("not used")
}

// photo describes a brand's image to cut out.
func photo() *Source {
	return &Source{ResourceID: uuid.Must(uuid.NewV7()), Name: " Mug.jpg ", SizeBytes: 3 << 20}
}

// clip describes a brand's video file to transcribe.
func clip() *Source {
	return &Source{ResourceID: uuid.Must(uuid.NewV7()), Name: " Interview.mp4 ", SizeBytes: 1 << 20}
}

func TestCheckJob(t *testing.T) {
	s := &JobService{providers: providers.NewSet(map[string]providers.Provider{models.KindVoice: {Name: "stub", Generator: stubVoice{}}})}
	tests := []struct {
		name       string
		req        NewJob
		want       models.JobOptions
		wantPrompt string
		wantFields map[string]string
	}{
		{"image defaults to square", NewJob{Kind: models.KindImage, Prompt: " A cup "}, models.JobOptions{Size: "square"}, "A cup", nil},
		{"image keeps its size", NewJob{Kind: models.KindImage, Prompt: "x", Options: models.JobOptions{Size: "landscape"}}, models.JobOptions{Size: "landscape"}, "x", nil},
		{"video defaults", NewJob{Kind: models.KindVideo, Prompt: "x"}, models.JobOptions{Orientation: "landscape", Seconds: 4}, "x", nil},
		{"voice defaults to the first voice", NewJob{Kind: models.KindVoice, Prompt: "Hi."}, models.JobOptions{Voice: "alloy"}, "Hi.", nil},
		{"blank prompt", NewJob{Kind: models.KindImage, Prompt: "  \n "}, models.JobOptions{Size: "square"}, "", map[string]string{"prompt": "must not be blank"}},
		{"image prompt too long", NewJob{Kind: models.KindImage, Prompt: strings.Repeat("a", 2001)}, models.JobOptions{}, "", map[string]string{"prompt": "must be at most 2000 characters"}},
		{"voice text may be longer", NewJob{Kind: models.KindVoice, Prompt: strings.Repeat("a", 4000)}, models.JobOptions{Voice: "alloy"}, strings.Repeat("a", 4000), nil},
		{"settings of another kind", NewJob{Kind: models.KindImage, Prompt: "x", Options: models.JobOptions{Seconds: 8, Voice: "coral"}}, models.JobOptions{}, "", map[string]string{"seconds": "does not apply to an image", "voice": "does not apply to an image"}},
		{"size on a voice", NewJob{Kind: models.KindVoice, Prompt: "x", Options: models.JobOptions{Size: "square"}}, models.JobOptions{}, "", map[string]string{"size": "does not apply to a voice"}},
		{"unknown voice", NewJob{Kind: models.KindVoice, Prompt: "x", Options: models.JobOptions{Voice: "nova"}}, models.JobOptions{}, "", map[string]string{"voice": "must be one of alloy, coral"}},
		{"video length", NewJob{Kind: models.KindVideo, Prompt: "x", Options: models.JobOptions{Seconds: 6}}, models.JobOptions{}, "", map[string]string{"seconds": "must be one of 4, 8, 12"}},
		{"subtitles default to srt, prompt optional", NewJob{Kind: models.KindSubtitles, Source: clip()}, models.JobOptions{Format: "srt"}, "", nil},
		{"subtitles keep format and language", NewJob{Kind: models.KindSubtitles, Prompt: " Ingrid Dahl ", Source: clip(), Options: models.JobOptions{Format: "vtt", Language: " NB "}}, models.JobOptions{Format: "vtt", Language: "nb"}, "Ingrid Dahl", nil},
		{"subtitles need a file", NewJob{Kind: models.KindSubtitles}, models.JobOptions{}, "", map[string]string{"source": "is required"}},
		{"subtitles file described badly", NewJob{Kind: models.KindSubtitles, Source: &Source{Name: " \t", SizeBytes: MaxSourceBytes + 1}}, models.JobOptions{}, "", map[string]string{"source.name": "must not be blank", "source.resource_id": "is required", "source.size_bytes": "must be from 1 to 536870912 bytes"}},
		{"subtitles file name with a line break", NewJob{Kind: models.KindSubtitles, Source: &Source{ResourceID: uuid.Must(uuid.NewV7()), Name: "a\nb.mp4", SizeBytes: 1}}, models.JobOptions{}, "", map[string]string{"source.name": "must be plain text"}},
		{"subtitles prompt too long", NewJob{Kind: models.KindSubtitles, Prompt: strings.Repeat("a", 501), Source: clip()}, models.JobOptions{}, "", map[string]string{"prompt": "must be at most 500 characters"}},
		{"subtitles language not a code", NewJob{Kind: models.KindSubtitles, Source: clip(), Options: models.JobOptions{Language: "eng"}}, models.JobOptions{}, "", map[string]string{"language": "must be a two-letter ISO 639-1 code, such as en"}},
		{"settings of other kinds on subtitles", NewJob{Kind: models.KindSubtitles, Source: clip(), Options: models.JobOptions{Size: "square", Voice: "alloy"}}, models.JobOptions{}, "", map[string]string{"size": "does not apply to subtitles", "voice": "does not apply to subtitles"}},
		{"cutout takes no settings", NewJob{Kind: models.KindCutout, Source: photo()}, models.JobOptions{}, "", nil},
		{"cutout needs an image", NewJob{Kind: models.KindCutout}, models.JobOptions{}, "", map[string]string{"source": "is required"}},
		{"cutout takes no prompt", NewJob{Kind: models.KindCutout, Prompt: "the mug", Source: photo()}, models.JobOptions{}, "", map[string]string{"prompt": "does not apply to a cutout"}},
		{"cutout image too large", NewJob{Kind: models.KindCutout, Source: &Source{ResourceID: uuid.Must(uuid.NewV7()), Name: "Poster.png", SizeBytes: MaxCutoutSourceBytes + 1}}, models.JobOptions{}, "", map[string]string{"source.size_bytes": "must be from 1 to 20971520 bytes"}},
		{"settings of other kinds on a cutout", NewJob{Kind: models.KindCutout, Source: photo(), Options: models.JobOptions{Size: "square", Format: "srt", Language: "en"}}, models.JobOptions{}, "", map[string]string{"size": "does not apply to a cutout", "format": "does not apply to a cutout", "language": "does not apply to a cutout"}},
		{"subtitle settings on an image", NewJob{Kind: models.KindImage, Prompt: "x", Source: clip(), Options: models.JobOptions{Format: "srt", Language: "en"}}, models.JobOptions{}, "", map[string]string{"format": "does not apply to an image", "language": "does not apply to an image", "source": "does not apply to an image"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := tt.req
			got, err := s.checkJob(&req)
			if tt.wantFields != nil {
				var invalid *ValidationError
				if !errors.As(err, &invalid) {
					t.Fatalf("err = %v, want a validation error", err)
				}
				if len(invalid.Fields) != len(tt.wantFields) {
					t.Fatalf("fields = %v, want %v", invalid.Fields, tt.wantFields)
				}
				for k, v := range tt.wantFields {
					if invalid.Fields[k] != v {
						t.Fatalf("fields[%s] = %q, want %q", k, invalid.Fields[k], v)
					}
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want || req.Prompt != tt.wantPrompt {
				t.Fatalf("options %+v prompt %q, want %+v %q", got, req.Prompt, tt.want, tt.wantPrompt)
			}
		})
	}
}
