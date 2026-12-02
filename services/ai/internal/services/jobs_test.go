package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/providers"
)

// stubVoice offers two voices and generates nothing.
type stubVoice struct{}

func (stubVoice) Voices() []string { return []string{"alloy", "coral"} }
func (stubVoice) Generate(context.Context, providers.Request, func(float64)) (*providers.Result, error) {
	return nil, errors.New("not used")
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
