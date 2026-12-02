package services

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	// MaxTagRunes is the longest tag.
	MaxTagRunes = 40
	// MaxTagsPerTemplate caps the tags on one template, so a tag list stays a
	// handful of labels rather than a description.
	MaxTagsPerTemplate = 10
)

// A tag starts with a letter or digit and holds letters, digits, spaces,
// hyphens and underscores. The rules match the brands service's file tags.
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

// normalizeTags normalizes each tag, drops duplicates and sorts the result.
// Invalid tags are dropped; the handler has refused them already.
func normalizeTags(raw []string) []string {
	tags := make([]string, 0, len(raw))
	for _, r := range raw {
		if tag, ok := NormalizeTag(r); ok && !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	slices.Sort(tags)
	return tags
}
