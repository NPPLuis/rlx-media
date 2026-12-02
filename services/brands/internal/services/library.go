package services

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxTagRunes is the longest tag.
	MaxTagRunes = 40
	// MaxTagsPerResource caps the tags on one file, so a tag list stays a
	// handful of labels rather than a description.
	MaxTagsPerResource = 20
	// MaxFolderNameRunes is the longest folder name.
	MaxFolderNameRunes = 100
)

// A tag starts with a letter or digit and holds letters, digits, spaces,
// hyphens and underscores.
var tagPattern = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} _-]*$`)

// NormalizeTag lowercases a tag and collapses its spaces. It returns false
// when the result is empty, too long or holds other characters.
func NormalizeTag(raw string) (string, bool) {
	tag := strings.ToLower(strings.Join(strings.Fields(raw), " "))
	if tag == "" || utf8.RuneCountInString(tag) > MaxTagRunes || !tagPattern.MatchString(tag) {
		return "", false
	}
	return tag, true
}

// CleanFolderName trims a folder name. It returns false when the name is
// empty, longer than MaxFolderNameRunes, holds a slash, a backslash or a
// control character, or is "." or "..".
func CleanFolderName(raw string) (string, bool) {
	name := strings.TrimSpace(raw)
	if !plainName(name) || utf8.RuneCountInString(name) > MaxFolderNameRunes {
		return "", false
	}
	return name, true
}

// CleanResourceName trims a new name for a file. The rules match what
// SanitizeFilename produces for uploads, but a bad name is refused rather
// than repaired, since the person typed it.
func CleanResourceName(raw string) (string, bool) {
	name := strings.TrimSpace(raw)
	if !plainName(name) || len(name) > maxFilenameBytes {
		return "", false
	}
	return name, true
}

func plainName(name string) bool {
	if name == "" || name == "." || name == ".." || !utf8.ValidString(name) {
		return false
	}
	for _, r := range name {
		if r == '/' || r == '\\' || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return false
		}
	}
	return true
}
