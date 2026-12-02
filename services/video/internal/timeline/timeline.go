// Package timeline defines the video editor's timeline document and checks
// it against the rules every project must follow: which items a track may
// hold, that items end after they start, stay within the timeline and do not
// overlap on their track, and that every value is in range.
package timeline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Limits of a timeline. Times are whole milliseconds.
const (
	MaxDuration      = 4 * 60 * 60 * 1000 // four hours
	MaxTracks        = 20
	MaxItemsPerTrack = 500
	MaxTrackName     = 50
	MaxText          = 500
	MinTransition    = 100
	MaxTransition    = 5000
	MaxVolume        = 2.0
	MinTextSize      = 8
	MaxTextSize      = 1000
	// maxErrors caps the problems reported for one document.
	maxErrors = 50
)

// Track kinds.
const (
	KindVideo = "video"
	KindAudio = "audio"
	KindText  = "text"
)

// Item types.
const (
	TypeClip = "clip"
	TypeText = "text"
)

// Media a clip can show or play.
const (
	MediaVideo = "video"
	MediaImage = "image"
	MediaAudio = "audio"
)

// Transition kinds. A fade comes in from the tracks below (black on the
// last one); the others come from the previous clip on the same track.
const (
	TransitionFade     = "fade"
	TransitionDissolve = "dissolve"
	TransitionWipe     = "wipe"
	TransitionSlide    = "slide"
)

// Empty is the document of a new project.
var Empty = json.RawMessage(`{"tracks":[]}`)

// Document is a checked timeline. Earlier tracks are drawn above later ones.
type Document struct {
	Tracks []Track `json:"tracks"`
}

// Track is one row of the timeline, holding items of one kind.
type Track struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Muted  bool   `json:"muted,omitempty"`
	Hidden bool   `json:"hidden,omitempty"`
	Items  []Item `json:"items"`
}

// Item is a clip or a text on a track. Start and End are timeline times;
// the fields that apply depend on Type and on the track's kind.
type Item struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Start int64  `json:"start"`
	End   int64  `json:"end"`

	// Clips.
	ResourceID string      `json:"resource_id,omitempty"`
	Media      string      `json:"media,omitempty"`
	Offset     int64       `json:"offset,omitempty"`
	Volume     *float64    `json:"volume,omitempty"`
	Transition *Transition `json:"transition,omitempty"`

	// Texts.
	Text       string   `json:"text,omitempty"`
	X          *float64 `json:"x,omitempty"`
	Y          *float64 `json:"y,omitempty"`
	Size       int64    `json:"size,omitempty"`
	Color      string   `json:"color,omitempty"`
	Weight     int64    `json:"weight,omitempty"`
	Align      string   `json:"align,omitempty"`
	Background string   `json:"background,omitempty"`

	// Audio clips and texts.
	FadeIn  int64 `json:"fade_in,omitempty"`
	FadeOut int64 `json:"fade_out,omitempty"`
}

// Transition leads into a clip over its first Duration milliseconds.
type Transition struct {
	Kind     string `json:"kind"`
	Duration int64  `json:"duration"`
}

// Errors maps the path of each invalid value, such as
// "document.tracks[0].items[2].end", to what is wrong with it.
type Errors map[string]string

// Parse checks raw against the rules and returns the document and its
// length, which is where its last item ends. The paths in the errors start
// with "document".
func Parse(raw []byte) (*Document, int64, Errors) {
	c := &checker{errs: Errors{}, ids: map[string]bool{}}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var root any
	if err := dec.Decode(&root); err != nil || dec.More() {
		c.fail("document", "must be valid JSON")
		return nil, 0, c.errs
	}
	duration := c.document("document", root)
	if len(c.errs) > 0 {
		return nil, 0, c.errs
	}
	var doc Document
	if err := json.Unmarshal(raw, &doc); err != nil {
		// The walk above accepts only values that decode.
		c.fail("document", "must match the timeline format")
		return nil, 0, c.errs
	}
	if doc.Tracks == nil {
		doc.Tracks = []Track{}
	}
	return &doc, duration, nil
}

var (
	idPattern    = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

type checker struct {
	errs Errors
	ids  map[string]bool
}

func (c *checker) fail(path, message string) {
	if len(c.errs) >= maxErrors {
		return
	}
	if _, seen := c.errs[path]; !seen {
		c.errs[path] = message
	}
}

// document checks the root object and returns the timeline's length.
func (c *checker) document(path string, v any) int64 {
	m, ok := c.object(path, v, "tracks")
	if !ok {
		return 0
	}
	tracks, ok := c.array(path+".tracks", m["tracks"], true, MaxTracks)
	if !ok {
		return 0
	}
	var duration int64
	for i, t := range tracks {
		duration = max(duration, c.track(fmt.Sprintf("%s.tracks[%d]", path, i), t))
	}
	return duration
}

// placed is an item whose times are valid, kept to check the track's order.
type placed struct {
	path       string
	start, end int64
	transition string // kind of a transition from the previous clip
	transDur   int64
}

func (c *checker) track(path string, v any) int64 {
	m, ok := c.object(path, v, "id", "kind", "name", "muted", "hidden", "items")
	if !ok {
		return 0
	}
	c.id(path, m)
	kind, _ := c.enum(path, m, "kind", true, KindVideo, KindAudio, KindText)
	c.text(path, m, "name", true, MaxTrackName)
	if _, set := m["muted"]; set && kind == KindText {
		c.fail(path+".muted", "applies only to video and audio tracks")
	} else {
		c.boolean(path, m, "muted")
	}
	if _, set := m["hidden"]; set && kind == KindAudio {
		c.fail(path+".hidden", "applies only to video and text tracks")
	} else {
		c.boolean(path, m, "hidden")
	}
	items, ok := c.array(path+".items", m["items"], true, MaxItemsPerTrack)
	if !ok || kind == "" {
		return 0
	}
	var all []placed
	for i, item := range items {
		if p, ok := c.item(fmt.Sprintf("%s.items[%d]", path, i), kind, item); ok {
			all = append(all, p)
		}
	}
	return c.order(all)
}

// order checks that the track's items do not overlap and that transitions
// from a previous clip have one that ends where they start. It returns where
// the track's last item ends.
func (c *checker) order(items []placed) int64 {
	sort.SliceStable(items, func(i, j int) bool { return items[i].start < items[j].start })
	var end int64
	for i, it := range items {
		var prev *placed
		if i > 0 {
			prev = &items[i-1]
			if it.start < prev.end {
				c.fail(it.path+".start", "overlaps another item on this track")
			}
		}
		if it.transition != "" && it.transition != TransitionFade {
			switch {
			case prev == nil || prev.end != it.start:
				c.fail(it.path+".transition.kind", "needs a clip on the same track that ends where this one starts")
			case it.transDur > prev.end-prev.start:
				c.fail(it.path+".transition.duration", "must not be longer than the previous clip")
			}
		}
		end = max(end, it.end)
	}
	return end
}

func (c *checker) item(path, kind string, v any) (placed, bool) {
	m, ok := v.(map[string]any)
	if !ok {
		c.fail(path, "must be an object")
		return placed{}, false
	}
	want := TypeClip
	if kind == KindText {
		want = TypeText
	}
	t, ok := c.str(path, m, "type", true)
	if ok && t != want {
		c.fail(path+".type", fmt.Sprintf("must be %s on a %s track", want, kind))
		return placed{}, false
	}
	if !ok {
		return placed{}, false
	}
	switch kind {
	case KindVideo:
		return c.videoClip(path, m)
	case KindAudio:
		return c.audioClip(path, m)
	default:
		return c.textItem(path, m)
	}
}

// times checks start and end and returns the item's place on the timeline.
func (c *checker) times(path string, m map[string]any) (placed, bool) {
	start, okStart := c.integer(path, m, "start", true, 0, MaxDuration-1, 0)
	end, okEnd := c.integer(path, m, "end", true, 1, MaxDuration, 0)
	if okStart && okEnd && end <= start {
		c.fail(path+".end", "must be after start")
		return placed{}, false
	}
	return placed{path: path, start: start, end: end}, okStart && okEnd
}

func (c *checker) videoClip(path string, m map[string]any) (placed, bool) {
	c.keys(path, m, "id", "type", "start", "end", "resource_id", "media", "offset", "volume", "transition")
	c.id(path, m)
	c.resource(path, m)
	media, _ := c.enum(path, m, "media", true, MediaVideo, MediaImage)
	p, ok := c.times(path, m)
	if media == MediaImage {
		c.notFor(path, m, "an image", "offset", "volume")
	} else {
		c.integer(path, m, "offset", false, 0, MaxDuration, 0)
		c.number(path, m, "volume", false, 0, MaxVolume)
	}
	if raw, set := m["transition"]; set {
		kind, dur := c.transition(path+".transition", raw)
		if ok && dur > p.end-p.start {
			c.fail(path+".transition.duration", "must not be longer than the clip")
		}
		p.transition, p.transDur = kind, dur
	}
	return p, ok
}

func (c *checker) audioClip(path string, m map[string]any) (placed, bool) {
	c.keys(path, m, "id", "type", "start", "end", "resource_id", "media", "offset", "volume", "fade_in", "fade_out")
	c.id(path, m)
	c.resource(path, m)
	c.enum(path, m, "media", true, MediaAudio, MediaVideo)
	c.integer(path, m, "offset", false, 0, MaxDuration, 0)
	c.number(path, m, "volume", false, 0, MaxVolume)
	p, ok := c.times(path, m)
	c.fades(path, m, p, ok)
	return p, ok
}

func (c *checker) textItem(path string, m map[string]any) (placed, bool) {
	c.keys(path, m, "id", "type", "start", "end", "text", "x", "y", "size", "color", "weight", "align", "background", "fade_in", "fade_out")
	c.id(path, m)
	c.text(path, m, "text", true, MaxText)
	c.number(path, m, "x", true, 0, 1)
	c.number(path, m, "y", true, 0, 1)
	c.integer(path, m, "size", true, MinTextSize, MaxTextSize, 0)
	c.color(path, m, "color", true)
	c.color(path, m, "background", false)
	if w, ok := c.integer(path, m, "weight", false, 0, 1000, 400); ok && w != 400 && w != 600 {
		c.fail(path+".weight", "must be 400 or 600")
	}
	c.enum(path, m, "align", false, "left", "center", "right")
	p, ok := c.times(path, m)
	c.fades(path, m, p, ok)
	return p, ok
}

func (c *checker) fades(path string, m map[string]any, p placed, timed bool) {
	in, okIn := c.integer(path, m, "fade_in", false, 0, MaxDuration, 0)
	out, okOut := c.integer(path, m, "fade_out", false, 0, MaxDuration, 0)
	if timed && okIn && okOut && in+out > p.end-p.start {
		c.fail(path+".fade_out", "the fades together must not be longer than the item")
	}
}

func (c *checker) transition(path string, v any) (string, int64) {
	m, ok := c.object(path, v, "kind", "duration")
	if !ok {
		return "", 0
	}
	kind, okKind := c.enum(path, m, "kind", true, TransitionFade, TransitionDissolve, TransitionWipe, TransitionSlide)
	dur, okDur := c.integer(path, m, "duration", true, MinTransition, MaxTransition, 0)
	if !okKind || !okDur {
		return "", 0
	}
	return kind, dur
}

// notFor reports the keys that do not apply to what, such as an image.
func (c *checker) notFor(path string, m map[string]any, what string, keys ...string) {
	for _, k := range keys {
		if _, set := m[k]; set {
			c.fail(path+"."+k, "does not apply to "+what)
		}
	}
}

func (c *checker) id(path string, m map[string]any) {
	id, ok := c.str(path, m, "id", true)
	if !ok {
		return
	}
	switch {
	case !idPattern.MatchString(id):
		c.fail(path+".id", "must be 1 to 64 letters, digits, - or _")
	case c.ids[id]:
		c.fail(path+".id", "is already used by another track or item")
	default:
		c.ids[id] = true
	}
}

func (c *checker) resource(path string, m map[string]any) {
	if s, ok := c.str(path, m, "resource_id", true); ok {
		if _, err := uuid.Parse(s); err != nil || len(s) != 36 {
			c.fail(path+".resource_id", "must be the ID of a file of the brand")
		}
	}
}

// object checks that v is an object and reports keys that are not allowed.
func (c *checker) object(path string, v any, allowed ...string) (map[string]any, bool) {
	m, ok := v.(map[string]any)
	if !ok {
		c.fail(path, "must be an object")
		return nil, false
	}
	c.keys(path, m, allowed...)
	return m, true
}

// keys reports the fields of m that are not allowed. The known ones are
// still checked, so one response lists every problem.
func (c *checker) keys(path string, m map[string]any, allowed ...string) {
	for k := range m {
		if !slices.Contains(allowed, k) {
			c.fail(path+"."+k, "is not a known field")
		}
	}
}

func (c *checker) array(path string, v any, required bool, maxLen int) ([]any, bool) {
	if v == nil {
		if required {
			c.fail(path, "is required")
		}
		return nil, !required
	}
	a, ok := v.([]any)
	if !ok {
		c.fail(path, "must be a list")
		return nil, false
	}
	if len(a) > maxLen {
		c.fail(path, "must have at most "+strconv.Itoa(maxLen)+" entries")
		return nil, false
	}
	return a, true
}

// str reads a string. A missing optional value reports false without an
// error.
func (c *checker) str(path string, m map[string]any, key string, required bool) (string, bool) {
	v, set := m[key]
	if !set {
		if required {
			c.fail(path+"."+key, "is required")
		}
		return "", false
	}
	s, ok := v.(string)
	if !ok {
		c.fail(path+"."+key, "must be text")
		return "", false
	}
	return s, true
}

func (c *checker) text(path string, m map[string]any, key string, required bool, maxLen int) {
	s, ok := c.str(path, m, key, required)
	switch {
	case !ok:
	case strings.TrimSpace(s) == "":
		c.fail(path+"."+key, "must not be blank")
	case utf8.RuneCountInString(s) > maxLen:
		c.fail(path+"."+key, "must be at most "+strconv.Itoa(maxLen)+" characters")
	}
}

func (c *checker) enum(path string, m map[string]any, key string, required bool, allowed ...string) (string, bool) {
	s, ok := c.str(path, m, key, required)
	if !ok {
		return "", false
	}
	if !slices.Contains(allowed, s) {
		c.fail(path+"."+key, "must be one of "+strings.Join(allowed, ", "))
		return "", false
	}
	return s, true
}

func (c *checker) color(path string, m map[string]any, key string, required bool) {
	if s, ok := c.str(path, m, key, required); ok && !colorPattern.MatchString(s) {
		c.fail(path+"."+key, "must be a hex color such as #1f6feb")
	}
}

func (c *checker) boolean(path string, m map[string]any, key string) {
	if v, set := m[key]; set {
		if _, ok := v.(bool); !ok {
			c.fail(path+"."+key, "must be true or false")
		}
	}
}

// integer reads a whole number in [lo, hi]. A missing optional value
// returns fallback and true.
func (c *checker) integer(path string, m map[string]any, key string, required bool, lo, hi, fallback int64) (int64, bool) {
	v, set := m[key]
	if !set {
		if required {
			c.fail(path+"."+key, "is required")
			return 0, false
		}
		return fallback, true
	}
	num, ok := v.(json.Number)
	var n int64
	var err error
	if ok {
		n, err = strconv.ParseInt(num.String(), 10, 64)
	}
	if !ok || err != nil {
		c.fail(path+"."+key, "must be a whole number")
		return 0, false
	}
	if n < lo || n > hi {
		c.fail(path+"."+key, fmt.Sprintf("must be between %d and %d", lo, hi))
		return 0, false
	}
	return n, true
}

func (c *checker) number(path string, m map[string]any, key string, required bool, lo, hi float64) {
	v, set := m[key]
	if !set {
		if required {
			c.fail(path+"."+key, "is required")
		}
		return
	}
	num, ok := v.(json.Number)
	var f float64
	var err error
	if ok {
		f, err = num.Float64()
	}
	if !ok || err != nil {
		c.fail(path+"."+key, "must be a number")
		return
	}
	if f < lo || f > hi {
		c.fail(path+"."+key, "must be between "+strconv.FormatFloat(lo, 'f', -1, 64)+" and "+strconv.FormatFloat(hi, 'f', -1, 64))
	}
}
