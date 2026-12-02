package services

import (
	"strings"
	"testing"
)

func TestNormalizeTag(t *testing.T) {
	tests := []struct {
		in, want string
		ok       bool
	}{
		{"Logo", "logo", true},
		{"  Social   Media ", "social media", true},
		{"print-ready_v2", "print-ready_v2", true},
		{"Café", "café", true},
		{"2026", "2026", true},
		{"", "", false},
		{"   ", "", false},
		{"-draft", "", false},
		{"a/b", "", false},
		{"tag!", "", false},
		{"tab\there", "tab here", true},
		{strings.Repeat("a", 40), strings.Repeat("a", 40), true},
		{strings.Repeat("a", 41), "", false},
		{strings.Repeat("é", 40), strings.Repeat("é", 40), true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, ok := NormalizeTag(tt.in)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("NormalizeTag(%q) = %q, %v; want %q, %v", tt.in, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestCleanFolderName(t *testing.T) {
	tests := []struct {
		in, want string
		ok       bool
	}{
		{"Campaigns", "Campaigns", true},
		{"  Spring 2027  ", "Spring 2027", true},
		{"Logos & marks", "Logos & marks", true},
		{"", "", false},
		{"  ", "", false},
		{".", "", false},
		{"..", "", false},
		{"a/b", "", false},
		{`a\b`, "", false},
		{"line\nbreak", "", false},
		{"zero​width", "", false},
		{strings.Repeat("é", 100), strings.Repeat("é", 100), true},
		{strings.Repeat("é", 101), "", false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, ok := CleanFolderName(tt.in)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("CleanFolderName(%q) = %q, %v; want %q, %v", tt.in, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestCleanResourceName(t *testing.T) {
	tests := []struct {
		in, want string
		ok       bool
	}{
		{"Brand guide.pdf", "Brand guide.pdf", true},
		{" logo.svg ", "logo.svg", true},
		{"../logo.svg", "", false},
		{"", "", false},
		{"bad\x00name", "", false},
		{"bad\xffname", "", false},
		{strings.Repeat("a", 255), strings.Repeat("a", 255), true},
		{strings.Repeat("a", 256), "", false},
		// 255 bytes is the limit, not 255 characters.
		{strings.Repeat("é", 128), "", false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, ok := CleanResourceName(tt.in)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("CleanResourceName(%q) = %q, %v; want %q, %v", tt.in, got, ok, tt.want, tt.ok)
			}
		})
	}
}
