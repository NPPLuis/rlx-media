package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/services"
)

// validate decodes body into dst and runs the binding rules, returning the
// field errors as the API reports them.
func validate(t *testing.T, body string, dst any) map[string]string {
	t.Helper()
	if err := json.Unmarshal([]byte(body), dst); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	err := binding.Validator.ValidateStruct(dst)
	if err == nil {
		return nil
	}
	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		t.Fatalf("unexpected error: %v", err)
	}
	return fieldErrors(invalid)
}

func TestCreateJobValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"image", `{"kind":"image","prompt":"A cup","size":"portrait"}`, nil},
		{"video", `{"kind":"video","prompt":"Waves","orientation":"portrait","seconds":8}`, nil},
		{"voice", `{"kind":"voice","prompt":"Hello.","voice":"coral"}`, nil},
		{"subtitles", `{"kind":"subtitles","format":"vtt","language":"nb","source":{"resource_id":"0190a8e2-7c1d-7d3e-9a4b-1c2d3e4f5a6b","name":"Interview.mp4","size_bytes":1048576}}`, nil},
		{"cutout", `{"kind":"cutout","source":{"resource_id":"0190a8e2-7c1d-7d3e-9a4b-1c2d3e4f5a6b","name":"Mug.jpg","size_bytes":2097152}}`, nil},
		{"missing kind", `{}`, map[string]string{"kind": "is required"}},
		{"unknown kind", `{"kind":"song","prompt":"x"}`, map[string]string{"kind": "must be one of image, video, voice, subtitles, cutout"}},
		{"unknown format", `{"kind":"subtitles","format":"ass"}`, map[string]string{"format": "must be one of srt, vtt"}},
		{"language not a code", `{"kind":"subtitles","language":"English"}`, map[string]string{"language": "must be a two-letter ISO 639-1 code, such as en"}},
		{"source incomplete", `{"kind":"subtitles","source":{"resource_id":"x","size_bytes":0}}`, map[string]string{"source.resource_id": "must be a UUID", "source.name": "is required", "source.size_bytes": "is required"}},
		{"source too large", `{"kind":"subtitles","source":{"resource_id":"0190a8e2-7c1d-7d3e-9a4b-1c2d3e4f5a6b","name":"a.mp4","size_bytes":536870913}}`, map[string]string{"source.size_bytes": "must be at most 536870912"}},
		{"long prompt", `{"kind":"voice","prompt":"` + strings.Repeat("é", 4097) + `"}`, map[string]string{"prompt": "must be at most 4096 characters"}},
		{"unknown size", `{"kind":"image","prompt":"x","size":"huge"}`, map[string]string{"size": "must be one of square, portrait, landscape"}},
		{"unknown orientation", `{"kind":"video","prompt":"x","orientation":"diagonal"}`, map[string]string{"orientation": "must be one of landscape, portrait"}},
		{"odd length", `{"kind":"video","prompt":"x","seconds":5}`, map[string]string{"seconds": "must be one of 4, 8, 12"}},
		{"resource ID", `{"resource_id":"nope"}`, map[string]string{"resource_id": "must be a UUID"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got map[string]string
			if strings.HasPrefix(tt.body, `{"resource_id"`) {
				got = validate(t, tt.body, &setResourceRequest{})
			} else {
				got = validate(t, tt.body, &createJobRequest{})
			}
			if len(got) != len(tt.want) {
				t.Fatalf("fields = %v, want %v", got, tt.want)
			}
			for k, v := range tt.want {
				if got[k] != v {
					t.Fatalf("fields[%q] = %q, want %q", k, got[k], v)
				}
			}
		})
	}
}

func TestAssistantValidation(t *testing.T) {
	tool := `{"name":"cut_at","description":"Cut the clip under the playhead.","input_schema":{"type":"object"}}`
	tests := []struct {
		name string
		body string
		dst  any
		want map[string]string
	}{
		{"conversation", `{"editor":"video","subject_id":"0190a8e2-7c1d-7d3e-9a4b-1c2d3e4f5a6b","title":"Spring cut"}`, &createConversationRequest{}, nil},
		{"conversation outside an editor", `{}`, &createConversationRequest{}, nil},
		{"unknown editor", `{"editor":"audio"}`, &createConversationRequest{}, map[string]string{"editor": "must be one of design, video"}},
		{"subject not a UUID", `{"editor":"video","subject_id":"x"}`, &createConversationRequest{}, map[string]string{"subject_id": "must be a UUID"}},
		{"long title", `{"title":"` + strings.Repeat("a", 121) + `"}`, &createConversationRequest{}, map[string]string{"title": "must be at most 120 characters"}},
		{"message", `{"text":"Cut the pauses","context":"Playhead at 3.2 s","tools":[` + tool + `]}`, &sendMessageRequest{}, nil},
		{"message without text", `{"tools":[]}`, &sendMessageRequest{}, map[string]string{"text": "is required"}},
		{"long message", `{"text":"` + strings.Repeat("é", 8001) + `"}`, &sendMessageRequest{}, map[string]string{"text": "must be at most 8000 characters"}},
		{"tool without schema", `{"text":"Hi","tools":[{"name":"x","description":"y"}]}`, &sendMessageRequest{}, map[string]string{"tools[0].input_schema": "is required"}},
		{"tool results", `{"results":[{"tool_use_id":"toolu_1","content":"Cut at 3.2 s."},{"tool_use_id":"toolu_2","content":"No clip there.","is_error":true}]}`, &toolResultsRequest{}, nil},
		{"no tool results", `{"results":[]}`, &toolResultsRequest{}, map[string]string{"results": "must list at least 1"}},
		{"empty tool result", `{"results":[{"tool_use_id":"toolu_1","content":""}]}`, &toolResultsRequest{}, map[string]string{"results[0].content": "is required"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validate(t, tt.body, tt.dst)
			if len(got) != len(tt.want) {
				t.Fatalf("fields = %v, want %v", got, tt.want)
			}
			for k, v := range tt.want {
				if got[k] != v {
					t.Fatalf("fields[%q] = %q, want %q", k, got[k], v)
				}
			}
		})
	}
}

func TestFileName(t *testing.T) {
	png, mp3, srt, vtt := "image/png", "audio/mpeg", "application/x-subrip", "text/vtt"
	interview, bare, mug := "Northwind interview, take 2.mp4", "voiceover", "Mug on the counter.jpg"
	tests := []struct {
		name string
		job  models.Job
		want string
	}{
		{"short prompt", models.Job{Kind: "image", Prompt: "A cup of coffee.", ContentType: &png}, "A cup of coffee.png"},
		{"cut at a word", models.Job{Kind: "voice", Prompt: "Fresh beans every Monday, roasted in small batches in the harbor district by people who care", ContentType: &mp3}, "Fresh beans every Monday, roasted in small batches in the.mp3"},
		{"separators and quotes", models.Job{Kind: "image", Prompt: `a/b\c "d"` + "\n", ContentType: &png}, "a b c d.png"},
		{"one long word", models.Job{Kind: "image", Prompt: strings.Repeat("x", 80), ContentType: &png}, strings.Repeat("x", 60) + ".png"},
		{"nothing usable", models.Job{Kind: "video", Prompt: " .. "}, "video"},
		{"subtitles after their file", models.Job{Kind: "subtitles", Prompt: "Ingrid Dahl", SourceName: &interview, ContentType: &srt}, "Northwind interview, take 2.srt"},
		{"cutout after its image", models.Job{Kind: "cutout", SourceName: &mug, ContentType: &png}, "Mug on the counter cutout.png"},
		{"subtitles of a file without extension", models.Job{Kind: "subtitles", SourceName: &bare, ContentType: &vtt}, "voiceover.vtt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fileName(&tt.job); got != tt.want {
				t.Fatalf("fileName = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		err      error
		status   int
		code     string
		hasField string
	}{
		{services.ErrNotConfigured, http.StatusServiceUnavailable, "not_configured", ""},
		{services.ErrAssistantNotConfigured, http.StatusServiceUnavailable, "not_configured", ""},
		{services.ErrBrandNotFound, http.StatusNotFound, "brand_not_found", ""},
		{services.ErrJobNotFound, http.StatusNotFound, "job_not_found", ""},
		{services.ErrForbidden, http.StatusForbidden, "forbidden", ""},
		{services.ErrJobNotDone, http.StatusConflict, "job_not_done", ""},
		{services.ErrAlreadySaved, http.StatusConflict, "already_saved", ""},
		{services.ErrJobNotWaiting, http.StatusConflict, "job_not_waiting", ""},
		{services.ErrConversationNotFound, http.StatusNotFound, "conversation_not_found", ""},
		{services.ErrConversationBusy, http.StatusConflict, "conversation_busy", ""},
		{services.ErrConversationFull, http.StatusConflict, "conversation_full", ""},
		{services.ErrNotWaitingForTools, http.StatusConflict, "not_waiting_for_tools", ""},
		{&services.ValidationError{Fields: map[string]string{"size": "does not apply to a voice"}}, http.StatusUnprocessableEntity, "validation_failed", "size"},
		{errors.New("pq: connection refused"), http.StatusInternalServerError, "internal_error", ""},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
			fail(c, tt.err)
			var body struct {
				Error struct {
					Code    string            `json:"code"`
					Message string            `json:"message"`
					Fields  map[string]string `json:"fields"`
				} `json:"error"`
			}
			json.Unmarshal(w.Body.Bytes(), &body)
			if w.Code != tt.status || body.Error.Code != tt.code {
				t.Fatalf("status %d code %q, want %d %q", w.Code, body.Error.Code, tt.status, tt.code)
			}
			if strings.Contains(body.Error.Message, "pq:") {
				t.Fatalf("internal message leaked: %q", body.Error.Message)
			}
			if tt.hasField != "" && body.Error.Fields[tt.hasField] == "" {
				t.Fatalf("fields = %v, want %s", body.Error.Fields, tt.hasField)
			}
		})
	}
}
