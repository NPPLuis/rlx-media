package timeline

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const resource = "01a22700-3c1e-7b45-9d0a-6f2e8c1b4a77"

// doc builds a document with one track of the given kind holding items.
func doc(kind string, items ...string) string {
	return fmt.Sprintf(`{"tracks":[{"id":"t1","kind":%q,"name":"Track","items":[%s]}]}`, kind, strings.Join(items, ","))
}

func clip(id string, start, end int, extra string) string {
	s := fmt.Sprintf(`{"id":%q,"type":"clip","resource_id":%q,"media":"video","start":%d,"end":%d`, id, resource, start, end)
	if extra != "" {
		s += "," + extra
	}
	return s + "}"
}

func audio(id string, start, end int, extra string) string {
	s := fmt.Sprintf(`{"id":%q,"type":"clip","resource_id":%q,"media":"audio","start":%d,"end":%d`, id, resource, start, end)
	if extra != "" {
		s += "," + extra
	}
	return s + "}"
}

func text(id string, start, end int, extra string) string {
	s := fmt.Sprintf(`{"id":%q,"type":"text","text":"Autumn roast","x":0.5,"y":0.8,"size":64,"color":"#ffffff","start":%d,"end":%d`, id, start, end)
	if extra != "" {
		s += "," + extra
	}
	return s + "}"
}

func TestParseAccepts(t *testing.T) {
	full := `{"tracks":[
		{"id":"titles","kind":"text","name":"Titles","hidden":false,"items":[` +
		text("title", 0, 2000, `"weight":600,"align":"left","background":"#000000","fade_in":200,"fade_out":300`) + `]},
		{"id":"main","kind":"video","name":"Main","muted":false,"items":[` +
		clip("a", 0, 4000, `"offset":1500,"volume":0.8`) + `,` +
		clip("b", 4000, 9000, `"transition":{"kind":"dissolve","duration":500}`) + `,` +
		`{"id":"logo","type":"clip","resource_id":"` + resource + `","media":"image","start":9000,"end":12000,"transition":{"kind":"fade","duration":400}}` + `]},
		{"id":"music","kind":"audio","name":"Music","muted":true,"items":[` +
		audio("m", 0, 12500, `"volume":1.5,"fade_in":1000,"fade_out":2000`) + `,` +
		`{"id":"v","type":"clip","resource_id":"` + resource + `","media":"video","start":12500,"end":13000}` + `]}
	]}`
	tests := []struct {
		name     string
		body     string
		duration int64
	}{
		{"empty", `{"tracks":[]}`, 0},
		{"empty track", `{"tracks":[{"id":"t","kind":"audio","name":"Voice","items":[]}]}`, 0},
		{"every field", full, 13000},
		{"items in any order", doc("video", clip("b", 5000, 6000, ""), clip("a", 0, 5000, "")), 6000},
		{"up to the limit", doc("video", clip("a", MaxDuration-1, MaxDuration, "")), MaxDuration},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, duration, errs := Parse([]byte(tt.body))
			if errs != nil {
				t.Fatalf("errors: %v", errs)
			}
			if duration != tt.duration {
				t.Fatalf("duration = %d, want %d", duration, tt.duration)
			}
			if d == nil || d.Tracks == nil {
				t.Fatalf("document = %+v", d)
			}
		})
	}

	d, _, _ := Parse([]byte(full))
	b := d.Tracks[1].Items[1]
	if b.Transition == nil || b.Transition.Kind != TransitionDissolve || b.Transition.Duration != 500 {
		t.Fatalf("transition = %+v", b.Transition)
	}
	if v := d.Tracks[2].Items[0].Volume; v == nil || *v != 1.5 {
		t.Fatalf("volume = %v", v)
	}
}

func TestParseRejects(t *testing.T) {
	const p = "document.tracks[0].items[0]"
	const q = "document.tracks[0].items[1]"
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"not JSON", `{"tracks":`, map[string]string{"document": "must be valid JSON"}},
		{"not an object", `[]`, map[string]string{"document": "must be an object"}},
		{"missing tracks", `{}`, map[string]string{"document.tracks": "is required"}},
		{"unknown root field", `{"tracks":[],"zoom":2}`, map[string]string{"document.zoom": "is not a known field"}},
		{"unknown fields do not hide other problems", `{"tracks":"all","zoom":2}`, map[string]string{
			"document.zoom":   "is not a known field",
			"document.tracks": "must be a list",
		}},
		{"unknown item field with a bad time", doc("video", clip("a", 10, 5, `"speed":2`)), map[string]string{
			p + ".speed": "is not a known field",
			p + ".end":   "must be after start",
		}},
		{"too many tracks", `{"tracks":[` + strings.TrimSuffix(strings.Repeat(`{},`, MaxTracks+1), ",") + `]}`,
			map[string]string{"document.tracks": "must have at most 20 entries"}},
		{"track fields", `{"tracks":[{"id":"a b","kind":"subtitle","name":" ","items":{}}]}`, map[string]string{
			"document.tracks[0].id":    "must be 1 to 64 letters, digits, - or _",
			"document.tracks[0].kind":  "must be one of video, audio, text",
			"document.tracks[0].name":  "must not be blank",
			"document.tracks[0].items": "must be a list",
		}},
		{"muted text track", `{"tracks":[{"id":"t","kind":"text","name":"T","muted":true,"items":[]}]}`,
			map[string]string{"document.tracks[0].muted": "applies only to video and audio tracks"}},
		{"hidden audio track", `{"tracks":[{"id":"t","kind":"audio","name":"A","hidden":"yes","items":[]}]}`,
			map[string]string{"document.tracks[0].hidden": "applies only to video and text tracks"}},
		{"duplicate IDs", `{"tracks":[{"id":"t","kind":"video","name":"A","items":[` + clip("t", 0, 10, "") + `]}]}`,
			map[string]string{p + ".id": "is already used by another track or item"}},
		{"ends before it starts", doc("video", clip("a", 5000, 4000, "")), map[string]string{p + ".end": "must be after start"}},
		{"ends when it starts", doc("video", clip("a", 5000, 5000, "")), map[string]string{p + ".end": "must be after start"}},
		{"negative start", doc("video", clip("a", -1, 10, "")), map[string]string{p + ".start": "must be between 0 and 14399999"}},
		{"past the limit", doc("video", clip("a", 0, MaxDuration+1, "")), map[string]string{p + ".end": "must be between 1 and 14400000"}},
		{"fractional time", doc("video", `{"id":"a","type":"clip","resource_id":"`+resource+`","media":"video","start":0.5,"end":10}`),
			map[string]string{p + ".start": "must be a whole number"}},
		{"overlap", doc("video", clip("a", 0, 5000, ""), clip("b", 4999, 6000, "")),
			map[string]string{q + ".start": "overlaps another item on this track"}},
		{"text on a video track", doc("video", text("a", 0, 10, "")), map[string]string{p + ".type": "must be clip on a video track"}},
		{"clip on a text track", doc("text", clip("a", 0, 10, "")), map[string]string{p + ".type": "must be text on a text track"}},
		{"bad clip fields", doc("video", `{"id":"a","type":"clip","resource_id":"logo.png","media":"audio","start":0,"end":10,"offset":-5,"volume":3}`), map[string]string{
			p + ".resource_id": "must be the ID of a file of the brand",
			p + ".media":       "must be one of video, image",
			p + ".offset":      "must be between 0 and 14400000",
			p + ".volume":      "must be between 0 and 2",
		}},
		{"image with source time", doc("video", `{"id":"a","type":"clip","resource_id":"`+resource+`","media":"image","start":0,"end":10,"offset":5,"volume":1}`), map[string]string{
			p + ".offset": "does not apply to an image",
			p + ".volume": "does not apply to an image",
		}},
		{"fades on a video clip", doc("video", clip("a", 0, 10, `"fade_in":5`)), map[string]string{p + ".fade_in": "is not a known field"}},
		{"transition on an audio clip", doc("audio", audio("a", 0, 1000, `"transition":{"kind":"fade","duration":100}`)),
			map[string]string{p + ".transition": "is not a known field"}},
		{"unknown transition", doc("video", clip("a", 0, 1000, `"transition":{"kind":"spin","duration":50}`)), map[string]string{
			p + ".transition.kind":     "must be one of fade, dissolve, wipe, slide",
			p + ".transition.duration": "must be between 100 and 5000",
		}},
		{"transition longer than the clip", doc("video", clip("a", 0, 300, `"transition":{"kind":"fade","duration":400}`)),
			map[string]string{p + ".transition.duration": "must not be longer than the clip"}},
		{"dissolve without a previous clip", doc("video", clip("a", 0, 1000, `"transition":{"kind":"dissolve","duration":200}`)),
			map[string]string{p + ".transition.kind": "needs a clip on the same track that ends where this one starts"}},
		{"dissolve across a gap", doc("video", clip("a", 0, 1000, ""), clip("b", 1500, 3000, `"transition":{"kind":"wipe","duration":200}`)),
			map[string]string{q + ".transition.kind": "needs a clip on the same track that ends where this one starts"}},
		{"dissolve longer than the previous clip", doc("video", clip("a", 0, 150, ""), clip("b", 150, 3000, `"transition":{"kind":"slide","duration":200}`)),
			map[string]string{q + ".transition.duration": "must not be longer than the previous clip"}},
		{"audio media", doc("audio", `{"id":"a","type":"clip","resource_id":"`+resource+`","media":"image","start":0,"end":10}`),
			map[string]string{p + ".media": "must be one of audio, video"}},
		{"fades longer than the clip", doc("audio", audio("a", 0, 1000, `"fade_in":600,"fade_out":500`)),
			map[string]string{p + ".fade_out": "the fades together must not be longer than the item"}},
		{"bad text fields", doc("text", `{"id":"a","type":"text","text":"","x":1.5,"y":-0.1,"size":4,"color":"white","background":"#12345","weight":500,"align":"justify","start":0,"end":10}`), map[string]string{
			p + ".text":       "must not be blank",
			p + ".x":          "must be between 0 and 1",
			p + ".y":          "must be between 0 and 1",
			p + ".size":       "must be between 8 and 1000",
			p + ".color":      "must be a hex color such as #1f6feb",
			p + ".background": "must be a hex color such as #1f6feb",
			p + ".weight":     "must be 400 or 600",
			p + ".align":      "must be one of left, center, right",
		}},
		{"text missing fields", doc("text", `{"id":"a","type":"text","start":0,"end":10}`), map[string]string{
			p + ".text":  "is required",
			p + ".x":     "is required",
			p + ".y":     "is required",
			p + ".size":  "is required",
			p + ".color": "is required",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, errs := Parse([]byte(tt.body))
			if len(errs) != len(tt.want) {
				t.Fatalf("errors = %v, want %v", errs, tt.want)
			}
			for k, v := range tt.want {
				if errs[k] != v {
					t.Fatalf("errors[%q] = %q, want %q (all: %v)", k, errs[k], v, errs)
				}
			}
		})
	}
}

func TestParseTextLength(t *testing.T) {
	item := map[string]any{"id": "a", "type": "text", "text": strings.Repeat("é", MaxText+1),
		"x": 0.5, "y": 0.5, "size": 40, "color": "#ffffff", "start": 0, "end": 10}
	raw, _ := json.Marshal(map[string]any{"tracks": []any{map[string]any{"id": "t", "kind": "text", "name": "T", "items": []any{item}}}})
	_, _, errs := Parse(raw)
	if errs["document.tracks[0].items[0].text"] != "must be at most 500 characters" || len(errs) != 1 {
		t.Fatalf("errors = %v", errs)
	}
	item["text"] = strings.Repeat("é", MaxText)
	raw, _ = json.Marshal(map[string]any{"tracks": []any{map[string]any{"id": "t", "kind": "text", "name": "T", "items": []any{item}}}})
	if _, _, errs := Parse(raw); errs != nil {
		t.Fatalf("errors = %v", errs)
	}
}

func TestParseCapsErrors(t *testing.T) {
	items := make([]string, 200)
	for i := range items {
		items[i] = clip(fmt.Sprintf("c%d", i), 10, 5, "")
	}
	_, _, errs := Parse([]byte(doc("video", items...)))
	if len(errs) != maxErrors {
		t.Fatalf("got %d errors, want %d", len(errs), maxErrors)
	}
}
