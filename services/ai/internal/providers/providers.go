// Package providers is the interface between the AI service and the
// external generation APIs. Each kind of generation (image, video, voice,
// subtitles, cutout) is served by the provider the configuration names; a
// kind without one is not configured, and the service says so instead of
// generating anything.
package providers

import (
	"context"
	"errors"
	"io"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
)

// Request is one generation: the kind, the prompt as it is sent (with the
// brand added) and the settings of the kind.
type Request struct {
	Kind    string
	Prompt  string
	Options models.JobOptions
	// Source is the path of the file the job works on. For subtitles it is
	// the sound to transcribe: a mono AAC file in an M4A container, taken
	// out of the brand's file. For a cutout it is the brand's image as it
	// was handed over. It is removed when Generate returns, so it must be
	// read by then.
	Source string
}

// Result is the generated file. The caller closes Body.
type Result struct {
	ContentType string
	Body        io.ReadCloser
}

// Generator generates one kind of file. progress, when the provider reports
// it, receives how far it got, from 0 to 1.
type Generator interface {
	Generate(ctx context.Context, req Request, progress func(float64)) (*Result, error)
}

// VoiceLister is implemented by a voice generator that offers a fixed set of
// voices.
type VoiceLister interface {
	Voices() []string
}

// Error is a failure in words for the person who asked, such as a refused
// prompt or a spent quota. Other errors are reported as a generic failure.
type Error struct {
	Reason string
	Err    error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Reason + ": " + e.Err.Error()
	}
	return e.Reason
}

func (e *Error) Unwrap() error { return e.Err }

// Reason returns the words for the person who asked about err, or fallback
// when err carries none.
func Reason(err error, fallback string) string {
	var pe *Error
	if errors.As(err, &pe) && pe.Reason != "" {
		return pe.Reason
	}
	return fallback
}

// Provider is a configured generator and the name of who serves it.
type Provider struct {
	Name string
	Generator
}

// Set holds the provider of each configured kind.
type Set struct {
	byKind map[string]Provider
}

// NewSet builds a set from the providers per kind. Kinds left out are not
// configured.
func NewSet(byKind map[string]Provider) *Set {
	s := &Set{byKind: map[string]Provider{}}
	for kind, p := range byKind {
		if p.Generator != nil {
			s.byKind[kind] = p
		}
	}
	return s
}

// Get returns the provider of kind and whether one is configured.
func (s *Set) Get(kind string) (Provider, bool) {
	p, ok := s.byKind[kind]
	return p, ok
}

// Voices returns the voices the voice provider offers, or nil.
func (s *Set) Voices() []string {
	p, ok := s.byKind[models.KindVoice]
	if !ok {
		return nil
	}
	if l, ok := p.Generator.(VoiceLister); ok {
		return l.Voices()
	}
	return nil
}
