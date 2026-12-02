package providers

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
)

// fakeOpenAI answers like the parts of the OpenAI API the provider uses.
type fakeOpenAI struct {
	t        *testing.T
	mu       sync.Mutex
	requests []string
	// errorStatus and errorBody, when set, answer every request.
	errorStatus int
	errorBody   string
	// polls is how many status reads a video takes to complete; fail ends
	// it as failed instead.
	polls int
	fail  bool
	got   map[string]string
	// transcript answers a transcription; a sample SRT file when empty.
	transcript string
}

const sampleSRT = "1\n00:00:00,000 --> 00:00:02,500\nFresh beans every Monday.\n\n"

func (f *fakeOpenAI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, r.Method+" "+r.URL.Path)
	if r.Header.Get("Authorization") != "Bearer sk-test" {
		f.t.Errorf("%s %s: authorization = %q", r.Method, r.URL.Path, r.Header.Get("Authorization"))
	}
	if f.errorStatus != 0 {
		w.WriteHeader(f.errorStatus)
		io.WriteString(w, f.errorBody)
		return
	}
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/v1/images/generations":
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		f.got = map[string]string{"model": body["model"].(string), "prompt": body["prompt"].(string), "size": body["size"].(string)}
		json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"b64_json": base64.StdEncoding.EncodeToString([]byte("PNGDATA"))}}})
	case r.Method == http.MethodPost && r.URL.Path == "/v1/audio/speech":
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		f.got = map[string]string{"model": body["model"].(string), "input": body["input"].(string), "voice": body["voice"].(string), "format": body["response_format"].(string)}
		w.Header().Set("Content-Type", "audio/mpeg")
		io.WriteString(w, "MP3DATA")
	case r.Method == http.MethodPost && r.URL.Path == "/v1/videos":
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			f.t.Errorf("video form: %v", err)
		}
		f.got = map[string]string{"model": r.FormValue("model"), "prompt": r.FormValue("prompt"), "seconds": r.FormValue("seconds"), "size": r.FormValue("size")}
		json.NewEncoder(w).Encode(map[string]any{"id": "video_1", "status": "queued", "progress": 0})
	case r.Method == http.MethodGet && r.URL.Path == "/v1/videos/video_1":
		f.polls--
		switch {
		case f.polls > 0:
			json.NewEncoder(w).Encode(map[string]any{"id": "video_1", "status": "in_progress", "progress": 50})
		case f.fail:
			json.NewEncoder(w).Encode(map[string]any{"id": "video_1", "status": "failed", "error": map[string]string{"code": "x", "message": "the scene could not be drawn"}})
		default:
			json.NewEncoder(w).Encode(map[string]any{"id": "video_1", "status": "completed", "progress": 100})
		}
	case r.Method == http.MethodPost && r.URL.Path == "/v1/audio/transcriptions":
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			f.t.Errorf("transcription form: %v", err)
		}
		f.got = map[string]string{"model": r.FormValue("model"), "format": r.FormValue("response_format"), "prompt": r.FormValue("prompt"), "language": r.FormValue("language")}
		if file, header, err := r.FormFile("file"); err == nil {
			b, _ := io.ReadAll(file)
			f.got["file"], f.got["file_name"] = string(b), header.Filename
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if f.transcript == "" {
			io.WriteString(w, sampleSRT)
		} else {
			io.WriteString(w, f.transcript)
		}
	case r.Method == http.MethodGet && r.URL.Path == "/v1/videos/video_1/content":
		w.Header().Set("Content-Type", "video/mp4")
		io.WriteString(w, "MP4DATA")
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func newFake(t *testing.T, f *fakeOpenAI) *OpenAI {
	f.t = t
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return &OpenAI{APIKey: "sk-test", BaseURL: srv.URL + "/v1", ImageModel: "gpt-image-1", VideoModel: "sora-2", VoiceModel: "gpt-4o-mini-tts", SubtitleModel: "whisper-1", PollEvery: time.Millisecond}
}

func read(t *testing.T, res *Result) string {
	t.Helper()
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestOpenAIGenerates(t *testing.T) {
	tests := []struct {
		name        string
		gen         func(o *OpenAI) Generator
		req         Request
		wantType    string
		wantBody    string
		wantSent    map[string]string
		wantRequest []string
	}{
		{
			name:     "image",
			gen:      (*OpenAI).Images,
			req:      Request{Kind: models.KindImage, Prompt: "a cup", Options: models.JobOptions{Size: "portrait"}},
			wantType: "image/png", wantBody: "PNGDATA",
			wantSent:    map[string]string{"model": "gpt-image-1", "prompt": "a cup", "size": "1024x1536"},
			wantRequest: []string{"POST /v1/images/generations"},
		},
		{
			name:     "voice",
			gen:      (*OpenAI).Voices,
			req:      Request{Kind: models.KindVoice, Prompt: "Hello there.", Options: models.JobOptions{Voice: "coral"}},
			wantType: "audio/mpeg", wantBody: "MP3DATA",
			wantSent:    map[string]string{"model": "gpt-4o-mini-tts", "input": "Hello there.", "voice": "coral", "format": "mp3"},
			wantRequest: []string{"POST /v1/audio/speech"},
		},
		{
			name:     "video, after polling",
			gen:      (*OpenAI).Videos,
			req:      Request{Kind: models.KindVideo, Prompt: "waves", Options: models.JobOptions{Orientation: "portrait", Seconds: 8}},
			wantType: "video/mp4", wantBody: "MP4DATA",
			wantSent:    map[string]string{"model": "sora-2", "prompt": "waves", "seconds": "8", "size": "720x1280"},
			wantRequest: []string{"POST /v1/videos", "GET /v1/videos/video_1", "GET /v1/videos/video_1", "GET /v1/videos/video_1/content"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeOpenAI{polls: 2}
			o := newFake(t, fake)
			var progress []float64
			res, err := tt.gen(o).Generate(context.Background(), tt.req, func(p float64) { progress = append(progress, p) })
			if err != nil {
				t.Fatal(err)
			}
			if res.ContentType != tt.wantType {
				t.Errorf("content type = %q, want %q", res.ContentType, tt.wantType)
			}
			if body := read(t, res); body != tt.wantBody {
				t.Errorf("body = %q, want %q", body, tt.wantBody)
			}
			for k, v := range tt.wantSent {
				if fake.got[k] != v {
					t.Errorf("sent %s = %q, want %q", k, fake.got[k], v)
				}
			}
			if strings.Join(fake.requests, ", ") != strings.Join(tt.wantRequest, ", ") {
				t.Errorf("requests = %v, want %v", fake.requests, tt.wantRequest)
			}
			if tt.req.Kind == models.KindVideo && (len(progress) != 2 || progress[0] != 0 || progress[1] != 0.5) {
				t.Errorf("progress = %v, want [0 0.5]", progress)
			}
		})
	}
}

func TestOpenAIFailures(t *testing.T) {
	image := Request{Kind: models.KindImage, Prompt: "a cup", Options: models.JobOptions{Size: "square"}}
	tests := []struct {
		name       string
		fake       *fakeOpenAI
		gen        func(o *OpenAI) Generator
		req        Request
		wantReason string
	}{
		{"wrong key", &fakeOpenAI{errorStatus: 401, errorBody: `{"error":{"message":"Incorrect API key provided: sk-t***"}}`}, (*OpenAI).Images, image, "The provider did not accept the configured API key."},
		{"rate limit", &fakeOpenAI{errorStatus: 429, errorBody: `{"error":{"message":"quota"}}`}, (*OpenAI).Images, image, "The provider's rate limit or quota was reached. Try again later."},
		{"moderation", &fakeOpenAI{errorStatus: 400, errorBody: `{"error":{"message":"Your request was rejected","code":"moderation_blocked"}}`}, (*OpenAI).Images, image, "The provider refused this prompt under its content rules."},
		{"other refusal", &fakeOpenAI{errorStatus: 400, errorBody: `{"error":{"message":"Invalid size.\n Use another."}}`}, (*OpenAI).Images, image, "The provider refused the request: Invalid size. Use another."},
		{"provider down", &fakeOpenAI{errorStatus: 502, errorBody: `oops`}, (*OpenAI).Voices, Request{Prompt: "hi", Options: models.JobOptions{Voice: "alloy"}}, "The provider failed. Try again later."},
		{"video failed", &fakeOpenAI{polls: 1, fail: true}, (*OpenAI).Videos, Request{Prompt: "x", Options: models.JobOptions{Orientation: "landscape", Seconds: 4}}, "The provider could not generate this video: the scene could not be drawn"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := newFake(t, tt.fake)
			_, err := tt.gen(o).Generate(context.Background(), tt.req, nil)
			if err == nil {
				t.Fatal("no error")
			}
			if got := Reason(err, "fallback"); got != tt.wantReason {
				t.Fatalf("reason = %q, want %q", got, tt.wantReason)
			}
		})
	}
}

func TestOpenAISubtitles(t *testing.T) {
	sound := filepath.Join(t.TempDir(), "sound.m4a")
	if err := os.WriteFile(sound, []byte("M4ADATA"), 0o600); err != nil {
		t.Fatal(err)
	}
	large := filepath.Join(t.TempDir(), "large.m4a")
	if err := os.WriteFile(large, make([]byte, MaxTranscriptionBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	vtt := "WEBVTT\n\n00:00.000 --> 00:02.500\nFresh beans every Monday.\n\n"
	tests := []struct {
		name       string
		transcript string
		req        Request
		wantType   string
		wantBody   string
		wantSent   map[string]string
		wantReason string
	}{
		{
			name:     "srt with a prompt and a language",
			req:      Request{Kind: models.KindSubtitles, Prompt: "Northwind Coffee. Oslo", Source: sound, Options: models.JobOptions{Format: "srt", Language: "nb"}},
			wantType: "application/x-subrip", wantBody: sampleSRT,
			wantSent: map[string]string{"model": "whisper-1", "format": "srt", "prompt": "Northwind Coffee. Oslo", "language": "nb", "file": "M4ADATA", "file_name": "sound.m4a"},
		},
		{
			name:       "vtt without a language",
			transcript: vtt,
			req:        Request{Kind: models.KindSubtitles, Source: sound, Options: models.JobOptions{Format: "vtt"}},
			wantType:   "text/vtt", wantBody: vtt,
			wantSent: map[string]string{"format": "vtt", "prompt": "", "language": ""},
		},
		{
			name:       "no speech",
			transcript: "WEBVTT\n\n",
			req:        Request{Kind: models.KindSubtitles, Source: sound, Options: models.JobOptions{Format: "vtt"}},
			wantReason: "No speech was found in the file.",
		},
		{
			name:       "too long",
			req:        Request{Kind: models.KindSubtitles, Source: large, Options: models.JobOptions{Format: "srt"}},
			wantReason: "The recording is too long for the provider: about 100 minutes can be transcribed at once.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeOpenAI{transcript: tt.transcript}
			res, err := newFake(t, fake).Subtitles().Generate(context.Background(), tt.req, nil)
			if tt.wantReason != "" {
				if got := Reason(err, "fallback"); got != tt.wantReason {
					t.Fatalf("reason = %q, want %q (err %v)", got, tt.wantReason, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if res.ContentType != tt.wantType {
				t.Errorf("content type = %q, want %q", res.ContentType, tt.wantType)
			}
			if body := read(t, res); body != tt.wantBody {
				t.Errorf("body = %q, want %q", body, tt.wantBody)
			}
			for k, v := range tt.wantSent {
				if fake.got[k] != v {
					t.Errorf("sent %s = %q, want %q", k, fake.got[k], v)
				}
			}
		})
	}
}

func TestOpenAIUnreachable(t *testing.T) {
	o := &OpenAI{APIKey: "sk-test", BaseURL: "http://127.0.0.1:1/v1", ImageModel: "gpt-image-1"}
	_, err := o.Images().Generate(context.Background(), Request{Prompt: "x", Options: models.JobOptions{Size: "square"}}, nil)
	if got := Reason(err, ""); got != "The provider could not be reached. Try again later." {
		t.Fatalf("reason = %q (err %v)", got, err)
	}
}

func TestOpenAIVideoStopsWithContext(t *testing.T) {
	o := newFake(t, &fakeOpenAI{polls: 1 << 30})
	o.PollEvery = 5 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err := o.Videos().Generate(ctx, Request{Prompt: "x", Options: models.JobOptions{Orientation: "landscape", Seconds: 4}}, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want the deadline", err)
	}
}

func TestSet(t *testing.T) {
	o := &OpenAI{}
	set := NewSet(map[string]Provider{
		models.KindImage: {Name: "openai", Generator: o.Images()},
		models.KindVoice: {Name: "openai", Generator: o.Voices()},
		models.KindVideo: {},
	})
	if _, ok := set.Get(models.KindVideo); ok {
		t.Fatal("video is configured without a generator")
	}
	if p, ok := set.Get(models.KindImage); !ok || p.Name != "openai" {
		t.Fatalf("image = %+v, %v", p, ok)
	}
	if v := set.Voices(); len(v) == 0 || v[0] != "alloy" {
		t.Fatalf("voices = %v", v)
	}
	if v := NewSet(nil).Voices(); v != nil {
		t.Fatalf("voices without a provider = %v", v)
	}
}
