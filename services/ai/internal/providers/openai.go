package providers

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// OpenAI calls the OpenAI API: the Images API for images, the Videos API
// (Sora) for videos, the speech endpoint for voice and the transcription
// endpoint for subtitles.
type OpenAI struct {
	APIKey        string
	BaseURL       string
	ImageModel    string
	VideoModel    string
	VoiceModel    string
	SubtitleModel string
	// Client sends the requests; http.DefaultClient when nil. Requests are
	// bounded by their context, not by a client timeout.
	Client *http.Client
	// PollEvery is how often a video's status is read; 5 seconds when zero.
	PollEvery time.Duration
}

// openAIVoices are the voices of the speech endpoint.
var openAIVoices = []string{"alloy", "ash", "ballad", "coral", "echo", "fable", "nova", "onyx", "sage", "shimmer", "verse"}

// imageSizes are the sizes of the GPT Image models.
var imageSizes = map[string]string{
	"square":    "1024x1024",
	"portrait":  "1024x1536",
	"landscape": "1536x1024",
}

// videoSizes are the frame sizes of Sora 2.
var videoSizes = map[string]string{
	"landscape": "1280x720",
	"portrait":  "720x1280",
}

// Images returns the image generator.
func (o *OpenAI) Images() Generator { return openAIImages{o} }

// Videos returns the video generator.
func (o *OpenAI) Videos() Generator { return openAIVideos{o} }

// Voices returns the voice generator.
func (o *OpenAI) Voices() Generator { return openAIVoice{o} }

// Subtitles returns the subtitle generator.
func (o *OpenAI) Subtitles() Generator { return openAISubtitles{o} }

type openAIImages struct{ o *OpenAI }

func (g openAIImages) Generate(ctx context.Context, req Request, _ func(float64)) (*Result, error) {
	size, ok := imageSizes[req.Options.Size]
	if !ok {
		return nil, fmt.Errorf("unknown image size %q", req.Options.Size)
	}
	body, _ := json.Marshal(map[string]any{"model": g.o.ImageModel, "prompt": req.Prompt, "size": size, "n": 1})
	var out struct {
		Data []struct {
			B64JSON string `json:"b64_json"`
			URL     string `json:"url"`
		} `json:"data"`
	}
	if err := g.o.doJSON(ctx, http.MethodPost, "/images/generations", "application/json", bytes.NewReader(body), &out); err != nil {
		return nil, err
	}
	if len(out.Data) == 0 {
		return nil, errors.New("the response holds no image")
	}
	if out.Data[0].B64JSON != "" {
		png, err := base64.StdEncoding.DecodeString(out.Data[0].B64JSON)
		if err != nil {
			return nil, fmt.Errorf("decode the image: %w", err)
		}
		return &Result{ContentType: "image/png", Body: io.NopCloser(bytes.NewReader(png))}, nil
	}
	if out.Data[0].URL != "" {
		// Older image models answer with a link instead of the bytes.
		r, err := http.NewRequestWithContext(ctx, http.MethodGet, out.Data[0].URL, nil)
		if err != nil {
			return nil, err
		}
		return g.o.file(r, "image/png")
	}
	return nil, errors.New("the response holds no image")
}

type openAIVoice struct{ o *OpenAI }

func (g openAIVoice) Voices() []string { return append([]string(nil), openAIVoices...) }

func (g openAIVoice) Generate(ctx context.Context, req Request, _ func(float64)) (*Result, error) {
	body, _ := json.Marshal(map[string]any{"model": g.o.VoiceModel, "input": req.Prompt, "voice": req.Options.Voice, "response_format": "mp3"})
	r, err := g.o.request(ctx, http.MethodPost, "/audio/speech", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	return g.o.file(r, "audio/mpeg")
}

type openAISubtitles struct{ o *OpenAI }

// MaxTranscriptionBytes is the largest file the transcription endpoint
// takes. At the 32 kbit/s the sound is taken out at, that is about 100
// minutes.
const MaxTranscriptionBytes = 25 << 20

// subtitleTypes are the content types of the subtitle formats.
var subtitleTypes = map[string]string{
	"srt": "application/x-subrip",
	"vtt": "text/vtt",
}

func (g openAISubtitles) Generate(ctx context.Context, req Request, _ func(float64)) (*Result, error) {
	contentType, ok := subtitleTypes[req.Options.Format]
	if !ok {
		return nil, fmt.Errorf("unknown subtitle format %q", req.Options.Format)
	}
	sound, err := os.ReadFile(req.Source)
	if err != nil {
		return nil, fmt.Errorf("read the sound: %w", err)
	}
	if len(sound) > MaxTranscriptionBytes {
		return nil, &Error{Reason: "The recording is too long for the provider: about 100 minutes can be transcribed at once."}
	}
	var form bytes.Buffer
	w := multipart.NewWriter(&form)
	fields := [][2]string{{"model", g.o.SubtitleModel}, {"response_format", req.Options.Format}}
	if req.Prompt != "" {
		fields = append(fields, [2]string{"prompt", req.Prompt})
	}
	if req.Options.Language != "" {
		fields = append(fields, [2]string{"language", req.Options.Language})
	}
	for _, f := range fields {
		if err := w.WriteField(f[0], f[1]); err != nil {
			return nil, err
		}
	}
	part, err := w.CreateFormFile("file", "sound.m4a")
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(sound); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	r, err := g.o.request(ctx, http.MethodPost, "/audio/transcriptions", w.FormDataContentType(), &form)
	if err != nil {
		return nil, err
	}
	res, err := g.o.file(r, contentType)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	// Subtitles are text; the cap guards against a broken answer.
	text, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err != nil {
		return nil, unreachable(ctx, err)
	}
	if !hasCues(text) {
		return nil, &Error{Reason: "No speech was found in the file."}
	}
	return &Result{ContentType: contentType, Body: io.NopCloser(bytes.NewReader(text))}, nil
}

// hasCues reports whether an SRT or WebVTT file holds any cue: a line with
// a time range.
func hasCues(text []byte) bool {
	for _, line := range strings.Split(string(text), "\n") {
		if strings.Contains(line, "-->") {
			return true
		}
	}
	return false
}

type openAIVideos struct{ o *OpenAI }

// openAIVideo is the Videos API's description of a video job.
type openAIVideo struct {
	ID       string  `json:"id"`
	Status   string  `json:"status"`
	Progress float64 `json:"progress"`
	Error    *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (g openAIVideos) Generate(ctx context.Context, req Request, progress func(float64)) (*Result, error) {
	size, ok := videoSizes[req.Options.Orientation]
	if !ok {
		return nil, fmt.Errorf("unknown video orientation %q", req.Options.Orientation)
	}
	var form bytes.Buffer
	w := multipart.NewWriter(&form)
	for _, f := range [][2]string{{"model", g.o.VideoModel}, {"prompt", req.Prompt}, {"seconds", strconv.Itoa(req.Options.Seconds)}, {"size", size}} {
		if err := w.WriteField(f[0], f[1]); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	var video openAIVideo
	if err := g.o.doJSON(ctx, http.MethodPost, "/videos", w.FormDataContentType(), &form, &video); err != nil {
		return nil, err
	}
	if video.ID == "" {
		return nil, errors.New("the response names no video")
	}
	every := g.o.PollEvery
	if every <= 0 {
		every = 5 * time.Second
	}
	for {
		switch video.Status {
		case "completed":
			r, err := g.o.request(ctx, http.MethodGet, "/videos/"+video.ID+"/content", "", nil)
			if err != nil {
				return nil, err
			}
			return g.o.file(r, "video/mp4")
		case "failed":
			reason := "The provider could not generate this video."
			if video.Error != nil && video.Error.Message != "" {
				reason = "The provider could not generate this video: " + clip(video.Error.Message)
			}
			return nil, &Error{Reason: reason}
		}
		if progress != nil {
			progress(min(1, max(0, video.Progress/100)))
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(every):
		}
		if err := g.o.doJSON(ctx, http.MethodGet, "/videos/"+video.ID, "", nil, &video); err != nil {
			return nil, err
		}
	}
}

// request builds an authorized request to the API.
func (o *OpenAI) request(ctx context.Context, method, path, contentType string, body io.Reader) (*http.Request, error) {
	r, err := http.NewRequestWithContext(ctx, method, o.BaseURL+path, body)
	if err != nil {
		return nil, err
	}
	r.Header.Set("Authorization", "Bearer "+o.APIKey)
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	return r, nil
}

func (o *OpenAI) client() *http.Client {
	if o.Client != nil {
		return o.Client
	}
	return http.DefaultClient
}

// doJSON sends a request and decodes a JSON answer into out.
func (o *OpenAI) doJSON(ctx context.Context, method, path, contentType string, body io.Reader, out any) error {
	r, err := o.request(ctx, method, path, contentType, body)
	if err != nil {
		return err
	}
	resp, err := o.client().Do(r)
	if err != nil {
		return unreachable(ctx, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return apiError(resp)
	}
	// Answers other than files are small; the cap guards against a broken
	// one.
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(out); err != nil {
		return fmt.Errorf("decode the answer of %s: %w", path, err)
	}
	return nil
}

// file sends a request whose answer is the generated file. The caller reads
// and closes the body.
func (o *OpenAI) file(r *http.Request, fallbackType string) (*Result, error) {
	resp, err := o.client().Do(r)
	if err != nil {
		return nil, unreachable(r.Context(), err)
	}
	if resp.StatusCode/100 != 2 {
		defer resp.Body.Close()
		return nil, apiError(resp)
	}
	contentType := fallbackType
	if ct := resp.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/octet-stream") && !strings.HasPrefix(ct, "application/json") {
		contentType, _, _ = strings.Cut(ct, ";")
	}
	return &Result{ContentType: strings.TrimSpace(contentType), Body: resp.Body}, nil
}

func unreachable(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return &Error{Reason: "The provider could not be reached. Try again later.", Err: err}
}

// apiError turns an error answer into the words for the person who asked.
func apiError(resp *http.Response) error {
	var body struct {
		Error struct {
			Message string `json:"message"`
			Code    any    `json:"code"`
			Type    string `json:"type"`
		} `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body)
	err := fmt.Errorf("status %d: %s", resp.StatusCode, clip(body.Error.Message))
	code := fmt.Sprint(body.Error.Code)
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return &Error{Reason: "The provider did not accept the configured API key.", Err: err}
	case resp.StatusCode == http.StatusTooManyRequests:
		return &Error{Reason: "The provider's rate limit or quota was reached. Try again later.", Err: err}
	case resp.StatusCode >= 500:
		return &Error{Reason: "The provider failed. Try again later.", Err: err}
	case code == "moderation_blocked" || code == "content_policy_violation" || strings.Contains(body.Error.Type, "moderation"):
		return &Error{Reason: "The provider refused this prompt under its content rules.", Err: err}
	case body.Error.Message != "":
		return &Error{Reason: "The provider refused the request: " + clip(body.Error.Message), Err: err}
	}
	return &Error{Reason: "The provider refused the request.", Err: err}
}

// clip keeps a provider message short enough to show.
func clip(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 300 {
		return string(r[:300]) + "…"
	}
	return s
}
