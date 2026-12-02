package main

import (
	"fmt"
	"math"
)

// The document format of the design editor (web/src/lib/design/scene.ts):
// {version: 1, background, nodes}, nodes bottom to top, positions in
// artboard pixels.

// node is one shape, text or image of a design.
type node map[string]any

// scene collects the nodes of one design and numbers their IDs.
type scene struct {
	nodes []node
}

func (s *scene) add(n node, kind, name string, x, y, w, h float64) {
	n["id"] = fmt.Sprintf("seed-%d", len(s.nodes)+1)
	n["type"] = kind
	n["name"] = name
	n["x"], n["y"], n["width"], n["height"] = x, y, w, h
	n["rotation"] = 0
	n["opacity"] = 1
	n["visible"] = true
	n["locked"] = false
	s.nodes = append(s.nodes, n)
}

func (s *scene) rect(name string, x, y, w, h float64, fill string, radius float64) {
	s.add(node{"fill": fill, "stroke": nil, "strokeWidth": 0, "radius": radius}, "rect", name, x, y, w, h)
}

func (s *scene) ellipse(name string, x, y, w, h float64, fill string) {
	s.add(node{"fill": fill, "stroke": nil, "strokeWidth": 0}, "ellipse", name, x, y, w, h)
}

// text places wrapped text. Its height is an estimate from an average glyph
// width; the editor measures the real lines when the design is opened.
func (s *scene) text(name, text string, x, y, w, size float64, weight int, family, align, fill string) {
	const lineHeight = 1.2
	perLine := math.Max(1, math.Floor(w/(size*0.55)))
	lines := math.Ceil(float64(len([]rune(text))) / perLine)
	s.add(node{
		"text":       text,
		"fontFamily": family,
		"fontSize":   size,
		"fontWeight": weight,
		"lineHeight": lineHeight,
		"align":      align,
		"fill":       fill,
	}, "text", name, x, y, w, math.Max(1, lines)*size*lineHeight)
}

func (s *scene) image(name, brandID, resourceID string, x, y, w, h float64) {
	s.add(node{"brandId": brandID, "resourceId": resourceID}, "image", name, x, y, w, h)
}

// size returns the artboard of a layout, matching the editor's formats.
func (l layout) size() (int, int) {
	switch l {
	case storyLayout:
		return 1080, 1920
	case squareLayout:
		return 1080, 1080
	case portraitLayout:
		return 1080, 1350
	default:
		return 1920, 1080
	}
}

// document builds the scene of a sample design. imageID is the resource ID
// of d.Image, or empty when the design has no image.
func document(b brand, d design, brandID, imageID string) map[string]any {
	dark := b.Colors[darkColor].Hex
	light := b.Colors[lightColor].Hex
	accent := b.Colors[accentColor].Hex
	w, h := d.Layout.size()
	W, H := float64(w), float64(h)
	s := &scene{}

	switch d.Layout {
	case storyLayout:
		if imageID != "" {
			s.image("Pattern", brandID, imageID, 0, 0, W, 760)
		} else {
			s.rect("Top band", 0, 0, W, 760, accent, 0)
		}
		s.rect("Accent bar", 96, 880, 160, 16, accent, 8)
		s.text("Title", d.Title, 96, 940, W-192, 128, 600, "serif", "left", dark)
		s.text("Body", d.Body, 96, 1260, W-192, 52, 400, "sans", "left", dark)
		s.text("Footer", d.Footer, 96, H-180, W-192, 36, 500, "sans", "left", dark)
	case squareLayout:
		s.ellipse("Circle", W-420, -140, 560, 560, accent)
		s.text("Title", d.Title, 96, 400, W-192, 112, 600, "serif", "left", light)
		s.text("Body", d.Body, 96, 680, W-192, 48, 400, "sans", "left", light)
		s.text("Footer", d.Footer, 96, H-150, W-192, 32, 500, "sans", "left", accent)
	case portraitLayout:
		if imageID != "" {
			s.image("Pattern", brandID, imageID, 0, 0, W, 540)
		}
		s.rect("Panel", 64, 480, W-128, 680, light, 24)
		s.text("Title", d.Title, 128, 560, W-256, 104, 600, "sans", "left", dark)
		s.text("Body", d.Body, 128, 840, W-256, 48, 400, "sans", "left", dark)
		s.rect("Accent bar", 128, 1060, 120, 12, accent, 6)
		s.text("Footer", d.Footer, 64, H-120, W-128, 32, 500, "sans", "center", light)
	default:
		if imageID != "" {
			s.image("Pattern", brandID, imageID, W-720, 0, 720, H)
		} else {
			s.rect("Side band", W-720, 0, 720, H, accent, 0)
		}
		s.text("Footer", d.Footer, 120, 120, 960, 36, 500, "sans", "left", accent)
		s.text("Title", d.Title, 120, 380, 1000, 104, 600, "serif", "left", light)
		s.text("Body", d.Body, 120, 680, 960, 44, 400, "sans", "left", light)
	}

	background := light
	if d.Layout == squareLayout || d.Layout == wideLayout || d.Layout == portraitLayout {
		background = dark
	}
	return map[string]any{"version": 1, "background": background, "nodes": s.nodes}
}
