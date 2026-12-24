package handlers

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/services"
)

func pngOf(t *testing.T, c color.Color, width, height int) string {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(picture, picture.Rect, image.NewUniform(c), image.Point{}, draw.Src)
	var out bytes.Buffer
	if err := png.Encode(&out, picture); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// form is a multipart body from triples of a field's name, its file name and
// its content. A field without a file name is text.
func form(t *testing.T, fields ...string) (body, contentType string) {
	t.Helper()
	var out bytes.Buffer
	w := multipart.NewWriter(&out)
	for i := 0; i < len(fields); i += 3 {
		create := func() (interface{ Write([]byte) (int, error) }, error) {
			if fields[i+1] == "" {
				return w.CreateFormField(fields[i])
			}
			return w.CreateFormFile(fields[i], fields[i+1])
		}
		part, err := create()
		if err == nil {
			_, err = part.Write([]byte(fields[i+2]))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.String(), w.FormDataContentType()
}

// file sends a request that answers with a file.
func (a *api) file(method, path, bearer, body string, headers ...string) *httptest.ResponseRecorder {
	a.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+bearer)
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	return rec
}

func (a *api) wantPNG(rec *httptest.ResponseRecorder, width, height int, cache string) {
	a.t.Helper()
	size, err := png.DecodeConfig(rec.Body)
	if rec.Code != http.StatusOK || err != nil || size.Width != width || size.Height != height {
		a.t.Fatalf("got %d, %dx%d, %v, want a picture of %dx%d", rec.Code, size.Width, size.Height, err, width, height)
	}
	if h := rec.Header(); h.Get("Content-Type") != "image/png" || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Cache-Control") != cache {
		a.t.Fatalf("headers = %v", h)
	}
}

func TestImagesOverHTTP(t *testing.T) {
	a := newAPI(t)
	brand, owner, editor, viewer := a.brand("Northwind Coffee")
	program := "/brands/" + brand + "/program"
	logo := program + "/images/logo"
	red := pngOf(t, color.RGBA{255, 0, 0, 255}, 30, 20)
	body, multi := form(t, "file", "logo.png", red)
	upload := []string{"Content-Type", multi}

	a.refused(http.StatusNotFound, "program_not_found", "PUT", logo+"?version=1", owner, body, upload...)
	if status, p := a.do("PUT", program, owner, programBody("")); status != http.StatusCreated || p["images"].(object)["logo"] != false ||
		p["background_design"] != nil || p["join_url"] != "https://cards.example.com/join/northwind-coffee" {
		t.Fatalf("create: %d %v", status, p)
	}
	a.refused(http.StatusUnauthorized, "unauthenticated", "PUT", logo+"?version=1", "", body, upload...)
	a.refused(http.StatusForbidden, "forbidden", "PUT", logo+"?version=1", viewer, body, upload...)
	a.refused(http.StatusConflict, "version_conflict", "PUT", logo+"?version=2", editor, body, upload...)
	a.refused(http.StatusNotFound, "image_not_found", "PUT", program+"/images/cover?version=1", editor, body, upload...)
	a.refused(http.StatusNotFound, "image_not_found", "GET", logo, viewer, "")
	for _, query := range []string{"", "?version=0", "?version=x", "?version=1&design_id=" + uuid.NewString() + "&design_version=2"} {
		a.refused(http.StatusBadRequest, "invalid_query", "PUT", logo+query, editor, body, upload...)
	}
	a.refused(http.StatusBadRequest, "invalid_body", "PUT", logo+"?version=1", editor, body)
	a.refused(http.StatusBadRequest, "invalid_body", "PUT", logo+"?version=1", editor, body[:len(body)-60], upload...)
	for name, content := range map[string][]string{"must be a PNG image": {"file", "logo.png", "<svg/>"}, "is required": {"logo", "logo.png", red}} {
		wrong, multi := form(t, content...)
		status, out := a.do("PUT", logo+"?version=1", editor, wrong, "Content-Type", multi)
		if fields, _ := out["error"].(object)["fields"].(object); status != http.StatusUnprocessableEntity || fields["file"] != name {
			t.Errorf("%s: %d %v", name, status, out)
		}
	}
	large, multiLarge := form(t, "file", "logo.png", red+strings.Repeat("x", services.MaxImageBytes+multipartOverhead))
	a.refused(http.StatusRequestEntityTooLarge, "image_too_large", "PUT", logo+"?version=1", editor, large, "Content-Type", multiLarge)

	status, p := a.do("PUT", logo+"?version=1", editor, body, upload...)
	if status != http.StatusOK || p["version"] != 2.0 || p["design_version"] != 2.0 || p["images"].(object)["logo"] != true {
		t.Fatalf("set the logo: %d %v", status, p)
	}
	rec := a.file("GET", logo, viewer, "")
	if rec.Body.String() != red {
		t.Error("another file came back")
	}
	a.wantPNG(rec, 30, 20, "private, no-cache")
	design := uuid.NewString()
	status, p = a.do("PUT", program+"/images/background?version=2&design_id="+design+"&design_version=4", editor, body, upload...)
	if from, _ := p["background_design"].(object); status != http.StatusOK || from["id"] != design || from["version"] != 4.0 {
		t.Fatalf("set the background: %d %v", status, p)
	}
	a.refused(http.StatusForbidden, "forbidden", "DELETE", logo+"?version=3", viewer, "")
	a.refused(http.StatusConflict, "version_conflict", "DELETE", logo+"?version=2", editor, "")
	if status, p = a.do("DELETE", logo+"?version=3", editor, ""); status != http.StatusOK || p["images"].(object)["logo"] != false || p["version"] != 4.0 {
		t.Fatalf("remove the logo: %d %v", status, p)
	}

	member := program + "/pictures/"
	a.wantPNG(a.file("GET", member+"strip-0-of-8.png", viewer, ""), 1125, 432, "private, no-cache")
	a.refused(http.StatusNotFound, "picture_not_found", "GET", member+"strip-9-of-8.png", viewer, "")
	a.refused(http.StatusNotFound, "brand_not_found", "GET", member+"strip-0-of-8.png", token(t, uuid.New()), "")
	a.refused(http.StatusUnauthorized, "unauthenticated", "GET", member+"strip-0-of-8.png", "", "")

	// The pictures customers and wallets see.
	pictures := "/public/programs/northwind-coffee/images/"
	const lasting = "public, max-age=31536000, immutable"
	a.wantPNG(a.file("GET", pictures+"4/hero-3-of-8.png", "", ""), 1032, 812, lasting)
	a.wantPNG(a.file("GET", pictures+"4/strip-0-of-12.png", "", ""), 1125, 432, lasting)
	a.wantPNG(a.file("GET", pictures+"4/logo.png", "", ""), 660, 660, lasting)
	a.wantPNG(a.file("GET", pictures+"1/logo.png", "", ""), 660, 660, "no-cache")
	for _, path := range []string{"5/logo.png", "0/logo.png", "x/logo.png", "4/hero-9-of-8.png", "4/logo.svg"} {
		a.refused(http.StatusNotFound, "picture_not_found", "GET", pictures+path, "", "")
	}
	a.refused(http.StatusNotFound, "program_not_found", "GET", "/public/programs/nobody/images/1/logo.png", "", "")
}

func TestPreviewOverHTTP(t *testing.T) {
	a := newAPI(t)
	brand, _, editor, viewer := a.brand("Northwind Coffee")
	preview := "/brands/" + brand + "/program/preview"
	drawing := func(extra string) string {
		return `{"band":"google","stamps":5,"stamps_required":8,"style":` + validStyle + extra + `}`
	}
	send := func(bearer string, fields ...string) *httptest.ResponseRecorder {
		body, multi := form(t, fields...)
		return a.file("POST", preview, bearer, body, "Content-Type", multi)
	}
	a.wantPNG(send(editor, "drawing", "", drawing("")), 1032, 812, "no-store")
	a.wantPNG(send(editor, "drawing", "", drawing(`,"band":"apple","stamps":0`)), 1125, 432, "no-store")
	stamp := pngOf(t, color.RGBA{0, 255, 0, 255}, 30, 30)
	a.wantPNG(send(editor, "drawing", "", drawing(""), "stamp", "stamp.png", stamp, "background", "", ""), 1032, 812, "no-store")

	for name, tt := range map[string]struct {
		bearer string
		fields []string
		status int
		want   string
	}{
		"a viewer":            {viewer, []string{"drawing", "", drawing("")}, http.StatusForbidden, `"forbidden"`},
		"no drawing":          {editor, []string{"stamp", "stamp.png", stamp}, http.StatusUnprocessableEntity, `"drawing":"is required"`},
		"not JSON":            {editor, []string{"drawing", "", "{"}, http.StatusBadRequest, `"invalid_body"`},
		"an unknown field":    {editor, []string{"drawing", "", drawing(`,"glow":1`)}, http.StatusBadRequest, `"invalid_body"`},
		"an unknown band":     {editor, []string{"drawing", "", drawing(`,"band":"samsung"`)}, http.StatusUnprocessableEntity, `"band":"must be one of google, apple"`},
		"too many stamps":     {editor, []string{"drawing", "", drawing(`,"stamps":9`)}, http.StatusUnprocessableEntity, `"stamps":"must not be more than stamps_required"`},
		"a broken picture":    {editor, []string{"drawing", "", drawing(""), "stamp", "stamp.png", "x"}, http.StatusUnprocessableEntity, `"stamp":"must be a PNG image"`},
		"a color that is not": {editor, []string{"drawing", "", strings.Replace(drawing(""), "#1f6f4a", "green", 1)}, http.StatusUnprocessableEntity, `"style.background"`},
	} {
		if rec := send(tt.bearer, tt.fields...); rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) {
			t.Errorf("%s: %d %s, want %d with %s", name, rec.Code, rec.Body, tt.status, tt.want)
		}
	}
	a.refused(http.StatusBadRequest, "invalid_body", "POST", preview, editor, drawing(""), "Content-Type", "application/json")
}
