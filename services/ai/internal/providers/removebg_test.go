package providers

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeImage puts an image to cut out in a temporary file.
func writeImage(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "source")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRemoveBGCutout(t *testing.T) {
	var got map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1.0/removebg" || r.Header.Get("X-Api-Key") != "rbg-test" {
			t.Errorf("request %s %s with key %q", r.Method, r.URL.Path, r.Header.Get("X-Api-Key"))
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("form: %v", err)
		}
		file, _, err := r.FormFile("image_file")
		if err != nil {
			t.Errorf("image_file: %v", err)
			return
		}
		b, _ := io.ReadAll(file)
		got = map[string]string{"size": r.FormValue("size"), "format": r.FormValue("format"), "image": string(b)}
		w.Header().Set("Content-Type", "image/png")
		io.WriteString(w, "PNG CUTOUT")
	}))
	defer srv.Close()

	r := &RemoveBG{APIKey: "rbg-test", BaseURL: srv.URL + "/v1.0", Size: "auto"}
	res, err := r.Cutouts().Generate(context.Background(), Request{Source: writeImage(t, "JPEG DATA")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.ContentType != "image/png" || string(body) != "PNG CUTOUT" {
		t.Fatalf("result %s %q", res.ContentType, body)
	}
	if got["size"] != "auto" || got["format"] != "png" || got["image"] != "JPEG DATA" {
		t.Fatalf("sent %v", got)
	}
}

func TestRemoveBGFailures(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		contentType string
		body        string
		wantReason  string
	}{
		{"bad key", 403, "application/json", `{"errors":[{"title":"Forbidden: API Key invalid","code":"auth_failed"}]}`, "The provider did not accept the configured API key."},
		{"no credits", 402, "application/json", `{"errors":[{"title":"Insufficient credits","code":"insufficient_credits"}]}`, "The provider's account has no credits left."},
		{"rate limit", 429, "application/json", `{"errors":[{"title":"Rate limit exceeded"}]}`, "The provider's rate limit or quota was reached. Try again later."},
		{"no subject", 400, "application/json", `{"errors":[{"title":"Could not identify foreground in image.","code":"unknown_foreground"}]}`, "The provider found no subject in the image to keep."},
		{"other refusal", 400, "application/json", `{"errors":[{"title":"Image too small","code":"resolution_too_low"}]}`, "The provider refused the image: Image too small"},
		{"no details", 400, "text/plain", `bad`, "The provider refused the image."},
		{"server error", 503, "text/plain", ``, "The provider failed. Try again later."},
		{"not an image", 200, "text/html", `<html>`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tt.contentType)
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			}))
			defer srv.Close()
			r := &RemoveBG{APIKey: "k", BaseURL: srv.URL, Size: "auto"}
			res, err := r.Cutouts().Generate(context.Background(), Request{Source: writeImage(t, "x")}, nil)
			if err == nil {
				res.Body.Close()
				t.Fatal("no error")
			}
			if got := Reason(err, ""); got != tt.wantReason {
				t.Fatalf("reason = %q, want %q (err %v)", got, tt.wantReason, err)
			}
		})
	}
}

func TestRemoveBGLimits(t *testing.T) {
	r := &RemoveBG{APIKey: "k", BaseURL: "http://127.0.0.1:1", Size: "auto"}
	big := writeImage(t, strings.Repeat("x", MaxRemoveBGBytes+1))
	if _, err := r.Cutouts().Generate(context.Background(), Request{Source: big}, nil); Reason(err, "") != "The image is larger than the 22 MB the provider takes." {
		t.Fatalf("too large: %v", err)
	}
	if _, err := r.Cutouts().Generate(context.Background(), Request{Source: writeImage(t, "x")}, nil); Reason(err, "") != "The provider could not be reached. Try again later." {
		t.Fatalf("unreachable: %v", err)
	}
}
