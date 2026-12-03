package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
)

// RemoveBG calls the remove.bg API, which removes the background of an
// image and answers with a PNG whose background is transparent.
type RemoveBG struct {
	APIKey  string
	BaseURL string
	// Size is the output resolution asked for: "auto" gives the largest the
	// account's plan allows, "preview" a small free one.
	Size string
	// Client sends the requests; http.DefaultClient when nil.
	Client *http.Client
}

// MaxRemoveBGBytes is the largest image remove.bg takes.
const MaxRemoveBGBytes = 22_000_000

// Cutouts returns the cutout generator.
func (r *RemoveBG) Cutouts() Generator { return removeBGCutouts{r} }

type removeBGCutouts struct{ r *RemoveBG }

func (g removeBGCutouts) Generate(ctx context.Context, req Request, _ func(float64)) (*Result, error) {
	image, err := os.ReadFile(req.Source)
	if err != nil {
		return nil, fmt.Errorf("read the image: %w", err)
	}
	if len(image) > MaxRemoveBGBytes {
		return nil, &Error{Reason: "The image is larger than the 22 MB the provider takes."}
	}
	var form bytes.Buffer
	w := multipart.NewWriter(&form)
	for _, f := range [][2]string{{"size", g.r.Size}, {"format", "png"}} {
		if err := w.WriteField(f[0], f[1]); err != nil {
			return nil, err
		}
	}
	part, err := w.CreateFormFile("image_file", "image")
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(image); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	hr, err := http.NewRequestWithContext(ctx, http.MethodPost, g.r.BaseURL+"/removebg", &form)
	if err != nil {
		return nil, err
	}
	hr.Header.Set("X-Api-Key", g.r.APIKey)
	hr.Header.Set("Content-Type", w.FormDataContentType())
	hr.Header.Set("Accept", "image/png")
	client := g.r.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(hr)
	if err != nil {
		return nil, unreachable(ctx, err)
	}
	if resp.StatusCode/100 != 2 {
		defer resp.Body.Close()
		return nil, removeBGError(resp)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "image/png") {
		resp.Body.Close()
		return nil, fmt.Errorf("the answer is %q, not a PNG image", ct)
	}
	return &Result{ContentType: "image/png", Body: resp.Body}, nil
}

// removeBGError turns an error answer of remove.bg into the words for the
// person who asked.
func removeBGError(resp *http.Response) error {
	var body struct {
		Errors []struct {
			Title string `json:"title"`
			Code  string `json:"code"`
		} `json:"errors"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body)
	title, code := "", ""
	if len(body.Errors) > 0 {
		title, code = body.Errors[0].Title, body.Errors[0].Code
	}
	err := fmt.Errorf("status %d: %s %s", resp.StatusCode, code, clip(title))
	switch {
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized:
		return &Error{Reason: "The provider did not accept the configured API key.", Err: err}
	case resp.StatusCode == http.StatusPaymentRequired:
		return &Error{Reason: "The provider's account has no credits left.", Err: err}
	case resp.StatusCode == http.StatusTooManyRequests:
		return &Error{Reason: "The provider's rate limit or quota was reached. Try again later.", Err: err}
	case resp.StatusCode >= 500:
		return &Error{Reason: "The provider failed. Try again later.", Err: err}
	case code == "unknown_foreground":
		return &Error{Reason: "The provider found no subject in the image to keep.", Err: err}
	case title != "":
		return &Error{Reason: "The provider refused the image: " + clip(title), Err: err}
	}
	return &Error{Reason: "The provider refused the image.", Err: err}
}
