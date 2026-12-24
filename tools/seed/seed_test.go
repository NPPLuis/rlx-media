package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

var hexColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// The sample data must pass the services' own validation and hang together.
func TestSampleDataIsConsistent(t *testing.T) {
	emails := map[string]bool{}
	for _, a := range accounts {
		if emails[a.Email] {
			t.Errorf("account %s listed twice", a.Email)
		}
		emails[a.Email] = true
		if a.Name == "" || utf8.RuneCountInString(a.Name) > 100 || strings.Contains(a.Email, " ") || !strings.Contains(a.Email, "@") {
			t.Errorf("account %s: invalid name or email", a.Email)
		}
	}

	brandNames := map[string]bool{}
	titles := map[string]bool{}
	for _, b := range brands {
		t.Run(b.Name, func(t *testing.T) {
			if brandNames[b.Name] {
				t.Errorf("brand name used twice")
			}
			brandNames[b.Name] = true
			if n := utf8.RuneCountInString(b.Name); n < 1 || n > 100 {
				t.Errorf("name length %d", n)
			}
			if utf8.RuneCountInString(b.Short) > 280 {
				t.Errorf("short description too long")
			}
			if !emails[b.Owner] {
				t.Errorf("owner %s is not a sample account", b.Owner)
			}
			if len(b.Colors) < 4 || len(b.Colors) > 12 {
				t.Errorf("%d colors, want 4 to 12", len(b.Colors))
			}
			for _, c := range b.Colors {
				if !hexColor.MatchString(c.Hex) || c.Name == "" || utf8.RuneCountInString(c.Name) > 40 {
					t.Errorf("invalid color %+v", c)
				}
			}
			if b.Initials == "" || len(b.Description) == 0 {
				t.Errorf("missing initials or description")
			}

			roles := map[string]string{b.Owner: "owner"}
			for _, c := range b.Collaborators {
				if !emails[c.Email] {
					t.Errorf("collaborator %s is not a sample account", c.Email)
				}
				if c.Email == b.Owner {
					t.Errorf("owner %s listed as a collaborator", c.Email)
				}
				if c.Role != "editor" && c.Role != "viewer" {
					t.Errorf("collaborator %s has role %q", c.Email, c.Role)
				}
				roles[c.Email] = c.Role
			}
			canEdit := func(email string) bool { return roles[email] == "owner" || roles[email] == "editor" }

			files := map[string]bool{}
			for _, f := range b.Files {
				if files[f.Name] {
					t.Errorf("file %s listed twice", f.Name)
				}
				files[f.Name] = true
				if !canEdit(f.By) {
					t.Errorf("file %s uploaded by %s, who cannot edit the brand", f.Name, f.By)
				}
				if f.Kind == textFile && f.Text == "" {
					t.Errorf("text file %s is empty", f.Name)
				}
			}
			for _, d := range b.Designs {
				if !canEdit(d.By) {
					t.Errorf("design %s made by %s, who cannot edit the brand", d.Name, d.By)
				}
				if d.Image != "" && !files[d.Image] {
					t.Errorf("design %s places %s, which is not one of the brand's files", d.Name, d.Image)
				}
				if d.Name == "" || utf8.RuneCountInString(d.Name) > 100 {
					t.Errorf("design name %q", d.Name)
				}
				if d.Template != nil {
					checkTemplate(t, d, emails, titles)
				}
			}
			if l := b.Loyalty; l != nil {
				checkLoyalty(t, l)
			}
		})
	}
	if len(titles) == 0 {
		t.Error("no design is published to the gallery")
	}
}

var (
	categories = map[string]bool{"post": true, "story": true, "banner": true, "presentation": true, "print": true, "other": true}
	// galleryTag is the gallery service's rule for a normalized tag.
	galleryTag = regexp.MustCompile(`^[\p{Ll}\p{N}_-]+( [\p{Ll}\p{N}_-]+)*$`)
)

// checkTemplate holds a sample template to the gallery's validation, and its
// likes to accounts that exist.
func checkTemplate(t *testing.T, d design, emails, titles map[string]bool) {
	t.Helper()
	tpl := d.Template
	if titles[tpl.Title] {
		t.Errorf("template title %q used twice", tpl.Title)
	}
	titles[tpl.Title] = true
	if n := utf8.RuneCountInString(strings.TrimSpace(tpl.Title)); n < 1 || n > 100 {
		t.Errorf("template %s: title length %d", d.Name, n)
	}
	if utf8.RuneCountInString(tpl.Description) > 1000 {
		t.Errorf("template %s: description too long", d.Name)
	}
	if !categories[tpl.Category] {
		t.Errorf("template %s: category %q", d.Name, tpl.Category)
	}
	if len(tpl.Tags) > 10 {
		t.Errorf("template %s: %d tags", d.Name, len(tpl.Tags))
	}
	for _, tag := range tpl.Tags {
		if n := utf8.RuneCountInString(tag); n > 40 || !galleryTag.MatchString(tag) {
			t.Errorf("template %s: tag %q", d.Name, tag)
		}
	}
	liked := map[string]bool{}
	for _, email := range tpl.Likes {
		if !emails[email] || liked[email] {
			t.Errorf("template %s: like by %s, not a sample account or listed twice", d.Name, email)
		}
		liked[email] = true
	}
}

var firstName = regexp.MustCompile(`^\p{L}[\p{L}\p{M} .'’-]*$`)

// checkLoyalty holds a sample loyalty card to the loyalty service's validation,
// and its customers to rewards they can have earned.
func checkLoyalty(t *testing.T, l *loyalty) {
	t.Helper()
	if n := utf8.RuneCountInString(l.Name); n < 1 || n > 60 {
		t.Errorf("loyalty card: name length %d", n)
	}
	if n := utf8.RuneCountInString(l.Reward); n < 1 || n > 80 {
		t.Errorf("loyalty card: reward length %d", n)
	}
	if l.Stamps < 3 || l.Stamps > 12 {
		t.Errorf("loyalty card: %d stamps", l.Stamps)
	}
	if utf8.RuneCountInString(l.Terms) > 2000 || utf8.RuneCountInString(l.Contact) > 300 || utf8.RuneCountInString(l.Operator) > 300 {
		t.Error("loyalty card: a text is too long")
	}
	for _, c := range l.Customers {
		if !firstName.MatchString(c.FirstName) || utf8.RuneCountInString(c.FirstName) > 40 {
			t.Errorf("customer %q", c.FirstName)
		}
		total := 0
		for _, stamps := range c.Visits {
			if stamps < 1 || stamps > 10 {
				t.Errorf("customer %s: %d stamps at once", c.FirstName, stamps)
			}
			total += stamps
		}
		if c.Used > total/l.Stamps {
			t.Errorf("customer %s used %d rewards and earned %d", c.FirstName, c.Used, total/l.Stamps)
		}
	}
}

func TestNewUUID(t *testing.T) {
	uuid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	first, second := newUUID(), newUUID()
	if !uuid.MatchString(first) || !uuid.MatchString(second) || first == second {
		t.Fatalf("got %s and %s", first, second)
	}
}

func TestGeneratedFiles(t *testing.T) {
	for _, b := range brands {
		t.Run(b.Name, func(t *testing.T) {
			for name, svg := range map[string][]byte{"logo": logoSVG(b), "palette": paletteSVG(b)} {
				if !bytes.HasPrefix(svg, []byte("<svg")) {
					t.Errorf("%s does not start with <svg", name)
				}
				if err := wellFormed(svg); err != nil {
					t.Errorf("%s is not well-formed XML: %v", name, err)
				}
			}
			raw, err := patternPNG(b)
			if err != nil {
				t.Fatal(err)
			}
			img, err := png.Decode(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("pattern is not a PNG: %v", err)
			}
			if got := img.Bounds().Dx(); got != 720 {
				t.Errorf("pattern width %d", got)
			}
		})
	}
}

func wellFormed(raw []byte) error {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	for {
		if _, err := dec.Token(); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
	}
}

func TestParseHex(t *testing.T) {
	tests := []struct {
		in      string
		r, g, b uint8
		wantErr bool
	}{
		{in: "#5c3a21", r: 0x5c, g: 0x3a, b: 0x21},
		{in: "#ffffff", r: 255, g: 255, b: 255},
		{in: "5c3a21", wantErr: true},
		{in: "#5c3a2", wantErr: true},
		{in: "#zzzzzz", wantErr: true},
	}
	for _, tt := range tests {
		got, err := parseHex(tt.in)
		if (err != nil) != tt.wantErr {
			t.Errorf("parseHex(%q) error = %v", tt.in, err)
			continue
		}
		if !tt.wantErr && (got.R != tt.r || got.G != tt.g || got.B != tt.b || got.A != 255) {
			t.Errorf("parseHex(%q) = %v", tt.in, got)
		}
	}
}

// Every design document must be one the editor reads back unchanged: known
// node types, finite boxes inside a sane range, hex paints and an image that
// points at the brand's file.
func TestDocuments(t *testing.T) {
	types := map[string]bool{"rect": true, "ellipse": true, "path": true, "text": true, "image": true}
	for _, b := range brands {
		for _, d := range b.Designs {
			t.Run(d.Name, func(t *testing.T) {
				imageID := ""
				if d.Image != "" {
					imageID = "resource-1"
				}
				doc := document(b, d, "brand-1", imageID)
				raw, err := json.Marshal(doc)
				if err != nil {
					t.Fatal(err)
				}
				var parsed struct {
					Version    int              `json:"version"`
					Background string           `json:"background"`
					Nodes      []map[string]any `json:"nodes"`
				}
				if err := json.Unmarshal(raw, &parsed); err != nil {
					t.Fatal(err)
				}
				if parsed.Version != 1 || !hexColor.MatchString(parsed.Background) || len(parsed.Nodes) == 0 {
					t.Fatalf("bad document header: %s", raw)
				}
				w, h := d.Layout.size()
				ids := map[string]bool{}
				images := 0
				for _, n := range parsed.Nodes {
					id, _ := n["id"].(string)
					if id == "" || ids[id] {
						t.Errorf("node id %q missing or repeated", id)
					}
					ids[id] = true
					if !types[n["type"].(string)] {
						t.Errorf("node %s has type %v", id, n["type"])
					}
					for _, key := range []string{"x", "y", "width", "height"} {
						v, ok := n[key].(float64)
						if !ok || v < -float64(w) || v > float64(w+h) {
							t.Errorf("node %s %s = %v", id, key, n[key])
						}
					}
					if fill, ok := n["fill"].(string); ok && !hexColor.MatchString(fill) {
						t.Errorf("node %s fill %q", id, fill)
					}
					if n["type"] == "image" {
						images++
						if n["brandId"] != "brand-1" || n["resourceId"] != "resource-1" {
							t.Errorf("image node points at %v/%v", n["brandId"], n["resourceId"])
						}
					}
				}
				if (d.Image != "") != (images > 0) {
					t.Errorf("design image %q but %d image nodes", d.Image, images)
				}
			})
		}
	}
}

func TestWaitForRetriesOnlyNotFound(t *testing.T) {
	tests := []struct {
		name      string
		failures  []error
		wantCalls int
		wantErr   bool
	}{
		{name: "succeeds at once", wantCalls: 1},
		{name: "404 then success", failures: []error{&apiError{Status: 404}, &apiError{Status: 404}}, wantCalls: 3},
		{name: "other error stops", failures: []error{&apiError{Status: 422}}, wantCalls: 1, wantErr: true},
		{name: "network error stops", failures: []error{errors.New("refused")}, wantCalls: 1, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			err := waitFor(t.Context(), 5*time.Second, func() error {
				calls++
				if calls <= len(tt.failures) {
					return tt.failures[calls-1]
				}
				return nil
			})
			if calls != tt.wantCalls || (err != nil) != tt.wantErr {
				t.Errorf("calls = %d, err = %v", calls, err)
			}
		})
	}
}

func TestClientDecodesErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"error":{"code":"validation_failed","message":"invalid","fields":{"name":"is required"}}}`))
	}))
	defer srv.Close()

	err := newClient(srv.URL).as("tok").json(t.Context(), http.MethodPost, "/x", map[string]string{}, nil)
	var apiErr *apiError
	if !errors.As(err, &apiErr) || apiErr.Status != 422 || apiErr.Code != "validation_failed" || apiErr.Fields["name"] != "is required" {
		t.Fatalf("err = %v", err)
	}
	if err := newClient(srv.URL).json(t.Context(), http.MethodGet, "/x", nil, nil); !hasStatus(err, http.StatusUnauthorized) {
		t.Fatalf("without a token: %v", err)
	}
}

// The loyalty service may never have heard of a brand that is older than itself.
// The seed then has to make the brands service announce it, without changing it.
func TestLoyaltyCardOfAnOlderBrand(t *testing.T) {
	for _, fresh := range []bool{true, false} {
		t.Run(fmt.Sprintf("fresh %v", fresh), func(t *testing.T) {
			asked, uploads, made := 0, 0, false
			keys := map[string]bool{}
			refuse := func(w http.ResponseWriter, code string) {
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprintf(w, `{"error":{"code":%q}}`, code)
			}
			action := func(w http.ResponseWriter, r *http.Request) {
				if key := r.Header.Get("Idempotency-Key"); key == "" || keys[key] {
					t.Errorf("%s has no key of its own", r.URL.Path)
				} else {
					keys[key] = true
				}
			}
			mux := http.NewServeMux()
			mux.HandleFunc("GET /brands/b1/program", func(w http.ResponseWriter, r *http.Request) {
				asked++
				switch {
				case made:
					fmt.Fprint(w, `{"slug":"northwind"}`)
				case uploads == 0 && (asked == 1 || !fresh):
					refuse(w, "brand_not_found")
				default:
					refuse(w, "program_not_found")
				}
			})
			mux.HandleFunc("PUT /brands/b1/program", func(w http.ResponseWriter, r *http.Request) {
				made = true
				fmt.Fprint(w, `{"slug":"northwind"}`)
			})
			mux.HandleFunc("GET /brands/b1/logo", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "<svg>theirs</svg>") })
			mux.HandleFunc("PUT /brands/b1/logo", func(w http.ResponseWriter, r *http.Request) {
				uploads++
				file, _, err := r.FormFile("file")
				if err != nil {
					t.Error(err)
					return
				}
				if raw, _ := io.ReadAll(file); string(raw) != "<svg>theirs</svg>" {
					t.Errorf("the logo became %q", raw)
				}
			})
			mux.HandleFunc("POST /public/programs/northwind/cards", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"card":{"code":"ABCD2345"}}`) })
			mux.HandleFunc("POST /brands/b1/cards/ABCD2345/stamps", action)
			mux.HandleFunc("POST /brands/b1/cards/ABCD2345/claims", action)
			srv := httptest.NewServer(mux)
			defer srv.Close()

			s := newSeeder(config{BrandsURL: srv.URL, LoyaltyURL: srv.URL})
			for run := range 2 {
				if err := s.ensureLoyalty(t.Context(), brands[0], "b1", fresh && run == 0); err != nil {
					t.Fatal(err)
				}
			}
			visits := 0
			for _, c := range brands[0].Loyalty.Customers {
				visits += len(c.Visits) + c.Used
			}
			if len(keys) != visits {
				t.Errorf("%d actions in two runs, want %d in the first and none in the second", len(keys), visits)
			}
			if want := map[bool]int{true: 0, false: 1}[fresh]; uploads != want {
				t.Errorf("the logo was uploaded %d times, want %d", uploads, want)
			}
		})
	}
}

func TestMissingFields(t *testing.T) {
	b := brands[0]
	tests := []struct {
		name   string
		detail brandView
		want   []string
	}{
		{name: "new brand", detail: brandView{Description: json.RawMessage(`[]`)}, want: []string{"colors", "description", "short_description"}},
		{name: "null description", detail: brandView{ShortDescription: "x", Colors: b.Colors, Description: json.RawMessage(`null`)}, want: []string{"description"}},
		{name: "complete", detail: brandView{ShortDescription: "edited", Colors: b.Colors[:1], Description: json.RawMessage(`[{"type":"paragraph"}]`)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := missingFields(b, tt.detail)
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want keys %v", got, tt.want)
			}
			for _, key := range tt.want {
				if _, ok := got[key]; !ok {
					t.Errorf("missing %s", key)
				}
			}
		})
	}
}
