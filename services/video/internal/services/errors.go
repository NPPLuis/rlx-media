// Package services holds the business rules of the video service.
package services

import "errors"

var (
	ErrInvalidToken    = errors.New("invalid or expired token")
	ErrBrandNotFound   = errors.New("brand not found")
	ErrProjectNotFound = errors.New("project not found")
	ErrForbidden       = errors.New("your role on this brand does not allow this")
	ErrVersionConflict = errors.New("the project was changed elsewhere")
	// ErrInvalidDocument is wrapped by DocumentError.
	ErrInvalidDocument = errors.New("the timeline breaks its rules")
)

// DocumentError lists what is wrong with a timeline, keyed by the path of
// each value, such as "document.tracks[0].items[2].end".
type DocumentError struct {
	Fields map[string]string
}

func (e *DocumentError) Error() string { return ErrInvalidDocument.Error() }

// Is lets errors.Is match ErrInvalidDocument.
func (e *DocumentError) Is(target error) bool { return target == ErrInvalidDocument }
