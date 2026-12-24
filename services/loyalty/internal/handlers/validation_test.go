package handlers

import (
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// decode reads body into dst the way bind does and returns the field errors
// as the API reports them. Any other problem is returned as the error.
func decode(body string, dst any) (map[string]string, error) {
	err := binding.JSON.BindBody([]byte(body), dst)
	var invalid validator.ValidationErrors
	if errors.As(err, &invalid) {
		return fieldErrors(invalid), nil
	}
	return nil, err
}

func wantFields(t *testing.T, body string, dst any, want map[string]string) {
	t.Helper()
	got, err := decode(body, dst)
	if err != nil {
		t.Fatalf("%s: %v", body, err)
	}
	if !maps.Equal(got, want) {
		t.Fatalf("fields = %v, want %v", got, want)
	}
}

const (
	validStyle = `{"version":1,"background":"#1f6f4a","text":"#ffffff","label":"#d9e8df","stamp":"#F2C14E","empty":"#2e8560",` +
		`"overlay":"#000000","overlay_opacity":0,"logo_background":"#1f6f4b","backdrop":"color","stamp_mark":"icon","icon":"coffee",` +
		`"shape":"circle","empty_slot":"outline","rows":"auto","align":"center","size":80}`
	validTexts = `{"version":1,"stamps_label":"Ștampile","rewards_label":"Premii","reward_message":"Ai câștigat un premiu",` +
		`"terms":"O ștampilă la fiecare cafea.\nNu se cumulează.","contact":"","links":[{"label":"Site","url":"https://northwind.example/ro"}]}`
)

// programBody is a valid request with fields added after the usual ones, so
// a repeated field wins.
func programBody(extra string) string {
	return `{"status":"active","name":"Card de cafea","reward":"O cafea gratuită","stamps_required":8,"style":` + validStyle +
		`,"texts":` + validTexts + extra + `}`
}

func TestProgramValidation(t *testing.T) {
	long := func(n int) string { return strings.Repeat("ă", n) }
	tests := []struct {
		name  string
		extra string
		want  map[string]string
	}{
		{"valid", ``, nil},
		{"with everything", `,"version":3,"display_name":"Northwind","daily_limit":10,"timezone":"Europe/London","locale":"en"`, nil},
		{"longest texts", `,"name":"` + long(60) + `","display_name":"` + long(60) + `","reward":"` + long(80) + `"`, nil},
		{"unknown status", `,"status":"open"`, map[string]string{"status": "must be one of draft, active, paused"}},
		{"no status", `,"status":""`, map[string]string{"status": "is required"}},
		{"blank name", `,"name":"  "`, map[string]string{"name": "must not be blank"}},
		{"long name", `,"name":"` + long(61) + `"`, map[string]string{"name": "must be at most 60 characters"}},
		{"name on two lines", `,"name":"Card\nde cafea"`, map[string]string{"name": "must be a single line of text"}},
		{"empty display name", `,"display_name":""`, map[string]string{"display_name": "must not be blank"}},
		{"blank reward", `,"reward":"\t"`, map[string]string{"reward": "must not be blank"}},
		{"long reward", `,"reward":"` + long(81) + `"`, map[string]string{"reward": "must be at most 80 characters"}},
		{"too few stamps", `,"stamps_required":2`, map[string]string{"stamps_required": "must be at least 3"}},
		{"too many stamps", `,"stamps_required":13`, map[string]string{"stamps_required": "must be at most 12"}},
		{"no stamps a day", `,"daily_limit":0`, map[string]string{"daily_limit": "must be at least 1"}},
		{"too many a day", `,"daily_limit":11`, map[string]string{"daily_limit": "must be at most 10"}},
		{"unknown time zone", `,"timezone":"Europe/Cluj"`, map[string]string{"timezone": "must be a time zone such as Europe/Bucharest"}},
		{"the server's time zone", `,"timezone":"Local"`, map[string]string{"timezone": "must be a time zone such as Europe/Bucharest"}},
		{"unknown language", `,"locale":"fr"`, map[string]string{"locale": "must be one of ro, en"}},
		{"negative version", `,"version":-1`, map[string]string{"version": "must be at least 0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := newProgramRequest()
			wantFields(t, programBody(tt.extra), &req, tt.want)
		})
	}
	req := newProgramRequest()
	wantFields(t, `{}`, &req, map[string]string{
		"status": "is required", "name": "is required", "reward": "is required", "stamps_required": "is required",
		"style.version": "is required", "style.background": "is required", "style.text": "is required", "style.label": "is required",
		"style.stamp": "is required", "style.empty": "is required", "style.overlay": "is required", "style.shape": "is required",
		"style.logo_background": "is required", "style.backdrop": "is required", "style.stamp_mark": "is required", "style.icon": "is required",
		"style.empty_slot": "is required", "style.rows": "is required", "style.align": "is required", "style.size": "is required",
		"texts.version": "is required", "texts.stamps_label": "is required", "texts.rewards_label": "is required", "texts.reward_message": "is required",
	})
}

// Leaving the daily limit out is not the same as setting it to null.
func TestProgramDefaults(t *testing.T) {
	one, four := 1, 4
	for _, tt := range []struct {
		extra string
		want  *int
	}{{``, &one}, {`,"daily_limit":4`, &four}, {`,"daily_limit":null`, nil}} {
		req := newProgramRequest()
		wantFields(t, programBody(tt.extra), &req, nil)
		if (req.DailyLimit == nil) != (tt.want == nil) || tt.want != nil && *req.DailyLimit != *tt.want {
			t.Errorf("%q: daily limit = %v, want %v", tt.extra, req.DailyLimit, tt.want)
		}
		if req.Timezone != "Europe/Bucharest" || req.Locale != "ro" {
			t.Errorf("time zone %q, language %q", req.Timezone, req.Locale)
		}
	}
	// Two requests must not share the default.
	first, second := newProgramRequest(), newProgramRequest()
	*first.DailyLimit = 9
	if *second.DailyLimit != 1 {
		t.Error("one request changed the default of another")
	}
}

func TestDesignValidation(t *testing.T) {
	const color = "must be a color such as #1f6f4a"
	tests := []struct {
		name     string
		old, new string // replaced in the valid body
		want     map[string]string
	}{
		{"color name", `"background":"#1f6f4a"`, `"background":"green"`, map[string]string{"style.background": color}},
		{"short color", `"text":"#ffffff"`, `"text":"#fff"`, map[string]string{"style.text": color}},
		{"color with opacity", `"label":"#d9e8df"`, `"label":"#d9e8dfcc"`, map[string]string{"style.label": color}},
		{"not hex", `"stamp":"#F2C14E"`, `"stamp":"#F2C14G"`, map[string]string{"style.stamp": color}},
		{"no color", `"empty":"#2e8560"`, `"empty":""`, map[string]string{"style.empty": "is required"}},
		{"opacity too high", `"overlay_opacity":0`, `"overlay_opacity":101`, map[string]string{"style.overlay_opacity": "must be at most 100"}},
		{"opacity below zero", `"overlay_opacity":0`, `"overlay_opacity":-1`, map[string]string{"style.overlay_opacity": "must be at least 0"}},
		{"unknown shape", `"shape":"circle"`, `"shape":"star"`, map[string]string{"style.shape": "must be one of circle, rounded, square, none"}},
		{"color behind the logo", `"logo_background":"#1f6f4b"`, `"logo_background":"none"`, map[string]string{"style.logo_background": color}},
		{"unknown backdrop", `"backdrop":"color"`, `"backdrop":"design"`, map[string]string{"style.backdrop": "must be one of color, image"}},
		{"unknown mark", `"stamp_mark":"icon"`, `"stamp_mark":"text"`, map[string]string{"style.stamp_mark": "must be one of icon, logo, image"}},
		{"unknown icon", `"icon":"coffee"`, `"icon":"../star"`, map[string]string{"style.icon": "must be one of the icons of the service"}},
		{"unknown empty slot", `"empty_slot":"outline"`, `"empty_slot":"x"`, map[string]string{"style.empty_slot": "must be one of outline, faded, image"}},
		{"three rows", `"rows":"auto"`, `"rows":"three"`, map[string]string{"style.rows": "must be one of auto, one, two"}},
		{"unknown alignment", `"align":"center"`, `"align":"top"`, map[string]string{"style.align": "must be one of left, center, right"}},
		{"too small", `"size":80`, `"size":49`, map[string]string{"style.size": "must be at least 50"}},
		{"too large", `"size":80`, `"size":101`, map[string]string{"style.size": "must be at most 100"}},
		{"a later style", `"version":1,"background"`, `"version":2,"background"`, map[string]string{"style.version": "must be 1"}},
		{"a later text", `"version":1,"stamps_label"`, `"version":2,"stamps_label"`, map[string]string{"texts.version": "must be 1"}},
		{"long label", `"Ștampile"`, `"` + strings.Repeat("ș", 21) + `"`, map[string]string{"texts.stamps_label": "must be at most 20 characters"}},
		{"blank message", `"Ai câștigat un premiu"`, `" "`, map[string]string{"texts.reward_message": "must not be blank"}},
		{"long terms", `Nu se cumulează.`, strings.Repeat("a", 2000), map[string]string{"texts.terms": "must be at most 2000 characters"}},
		{"long operator", `"contact":""`, `"contact":"","operator":"` + strings.Repeat("a", 301) + `"`, map[string]string{"texts.operator": "must be at most 300 characters"}},
		{"zero byte in the terms", `Nu se cumulează.`, `\u0000`, map[string]string{"texts.terms": "must be plain text"}},
		{"link without a scheme", `https://northwind.example/ro`, `northwind.example`, map[string]string{"texts.links[0].url": "must be an address that starts with http:// or https://"}},
		{"link that runs code", `https://northwind.example/ro`, `javascript:alert(1)`, map[string]string{"texts.links[0].url": "must be an address that starts with http:// or https://"}},
		{"link without a label", `"label":"Site"`, `"label":""`, map[string]string{"texts.links[0].label": "is required"}},
		{"too many links", `[{"label":"Site","url":"https://northwind.example/ro"}]`,
			`[` + strings.Repeat(`{"label":"Site","url":"https://northwind.example"},`, 5) + `{"label":"Site","url":"https://northwind.example"}]`,
			map[string]string{"texts.links": "must be at most 5 items"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := programBody("")
			if strings.Count(body, tt.old) != 1 {
				t.Fatalf("%q is in the body %d times", tt.old, strings.Count(body, tt.old))
			}
			req := newProgramRequest()
			wantFields(t, strings.Replace(body, tt.old, tt.new, 1), &req, tt.want)
		})
	}
}

func TestUnknownFieldsAreRefused(t *testing.T) {
	for name, body := range map[string]string{
		"in the program": programBody(`,"stamp_required":9`),
		"in the style":   strings.Replace(programBody(""), `"shape"`, `"glow":true,"shape"`, 1),
		"in the texts":   strings.Replace(programBody(""), `"terms"`, `"footer":"x","terms"`, 1),
		"in a link":      strings.Replace(programBody(""), `"url"`, `"icon":"x","url"`, 1),
	} {
		req := newProgramRequest()
		if fields, err := decode(body, &req); err == nil || !strings.Contains(err.Error(), "unknown field") {
			t.Errorf("%s: fields %v, err %v", name, fields, err)
		}
	}
}

func TestStampValidation(t *testing.T) {
	for body, want := range map[string]map[string]string{
		`{"count":1}`:  nil,
		`{"count":10}`: nil,
		`{}`:           {"count": "is required"},
		`{"count":0}`:  {"count": "is required"},
		`{"count":-1}`: {"count": "must be at least 1"},
		`{"count":11}`: {"count": "must be at most 10"},
	} {
		wantFields(t, body, &stampRequest{}, want)
	}
	for _, body := range []string{`{"count":"2"}`, `{"count":1.5}`, `[1]`, ``, `{"count":1,"note":"x"}`} {
		if fields, err := decode(body, &stampRequest{}); err == nil {
			t.Errorf("%s was accepted: %v", body, fields)
		}
	}
}

func TestJoinValidation(t *testing.T) {
	const name = "must be a name made of letters, spaces, hyphens, dots and apostrophes"
	for first, want := range map[string]string{
		"Ana":                   "",
		" Ana Maria ":           "",
		"Ștefan-Țuțu":           "",
		"D'Angelo":              "",
		"O’Neil":                "",
		"J. R.":                 "",
		"Zoe\u0308":             "", // an accent as a character of its own
		"明":                     "",
		strings.Repeat("ă", 40): "",
		strings.Repeat("ă", 41): "must be at most 40 characters",
		"":                      "is required",
		"   ":                   name,
		"-Ana":                  name,
		"Ana1":                  name,
		"ana@example.com":       name,
		"<b>Ana</b>":            name,
		"Ana\nMaria":            name,
		"Ana 🙂":                 name,
	} {
		var fields map[string]string
		if want != "" {
			fields = map[string]string{"first_name": want}
		}
		wantFields(t, fmt.Sprintf(`{"first_name":%q,"accepted_terms":true}`, first), &joinRequest{}, fields)
	}
	for _, body := range []string{`{"first_name":"Ana"}`, `{"first_name":"Ana","accepted_terms":false}`} {
		wantFields(t, body, &joinRequest{}, map[string]string{"accepted_terms": "must be accepted"})
	}
}
