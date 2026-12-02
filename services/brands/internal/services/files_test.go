package services

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"logo.png", "logo.png"},
		{"../../etc/passwd", "passwd"},
		{`C:\Users\ana\brief.pdf`, "brief.pdf"},
		{"bad\x00na\nme.txt", "badname.txt"},
		{"  spaced.svg  ", "spaced.svg"},
		{"..", "file"},
		{"", "file"},
		{"dir/", "file"},
		{"right\u202eto-left.exe", "rightto-left.exe"},
		{"café.jpg", "café.jpg"},
	}
	for _, tt := range tests {
		if got := SanitizeFilename(tt.in); got != tt.want {
			t.Errorf("SanitizeFilename(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSanitizeFilenameLength(t *testing.T) {
	long := strings.Repeat("é", 200) + ".png"
	got := SanitizeFilename(long)
	if len(got) > maxFilenameBytes {
		t.Fatalf("length %d is over %d", len(got), maxFilenameBytes)
	}
	if !utf8.ValidString(got) {
		t.Fatal("cut inside a rune")
	}
	if !strings.HasSuffix(got, ".png") {
		t.Fatalf("lost the extension: %q", got)
	}
}

var (
	pngHead  = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	jpegHead = []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00")
	webpHead = []byte("RIFF\x24\x00\x00\x00WEBPVP8 ")
	gifHead  = []byte("GIF89a\x01\x00\x01\x00")
)

func TestLogoContentType(t *testing.T) {
	tests := []struct {
		name string
		head []byte
		want string
		ok   bool
	}{
		{"png", pngHead, "image/png", true},
		{"jpeg", jpegHead, "image/jpeg", true},
		{"webp", webpHead, "image/webp", true},
		{"plain svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), "image/svg+xml", true},
		{"svg with prolog", []byte("\xef\xbb\xbf<?xml version=\"1.0\"?>\n<!-- made by hand -->\n<!DOCTYPE svg>\n<svg viewBox=\"0 0 1 1\"></svg>"), "image/svg+xml", true},
		{"gif is not accepted", gifHead, "image/gif", false},
		{"html is not svg", []byte("<html><svg></svg></html>"), "text/html; charset=utf-8", false},
		{"svgfoo is not svg", []byte("<svgfoo></svgfoo>"), "", false},
		{"pdf", []byte("%PDF-1.7\n"), "application/pdf", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := LogoContentType(tt.head)
			if ok != tt.ok || (tt.want != "" && got != tt.want) {
				t.Fatalf("LogoContentType = %q, %v; want %q, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestSniffContentType(t *testing.T) {
	tests := []struct {
		name     string
		head     []byte
		filename string
		want     string
	}{
		{"content wins over the extension", pngHead, "photo.pdf", "image/png"},
		{"svg", []byte("<svg></svg>"), "x.txt", "image/svg+xml"},
		{"unknown binary falls back to the extension", []byte{0x00, 0x01, 0x02, 0xfe}, "font.woff2", "font/woff2"},
		{"unknown binary without a known extension", []byte{0x00, 0x01, 0x02, 0xfe}, "blob.zzz", "application/octet-stream"},
		{"mp4 by content", []byte("\x00\x00\x00\x20ftypisom\x00\x00\x02\x00isomiso2avc1mp41"), "clip.bin", "video/mp4"},
		{"quicktime by content", []byte("\x00\x00\x00\x14ftypqt  \x00\x00\x00\x00qt  "), "clip", "video/quicktime"},
		{"m4a is sound, not video", []byte("\x00\x00\x00\x20ftypM4A \x00\x00\x00\x00M4A mp42isom"), "song.mp4", "audio/mp4"},
		{"mp3 with an id3 tag", []byte("ID3\x04\x00\x00\x00\x00\x00\x00"), "song.bin", "audio/mpeg"},
		{"media extension without a sniffable head", []byte{0x00, 0x01, 0x02, 0xfe}, "voice.M4A", "audio/mp4"},
		{"matroska is sniffed as webm", []byte{0x1a, 0x45, 0xdf, 0xa3, 0x01}, "take.mkv", "video/webm"},
		{"quicktime by extension", []byte{0x00, 0x01, 0x02, 0xfe}, "take.MOV", "video/quicktime"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SniffContentType(tt.head, tt.filename); got != tt.want {
				t.Fatalf("SniffContentType = %q, want %q", got, tt.want)
			}
		})
	}
}
