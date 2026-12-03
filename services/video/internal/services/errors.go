// Package services holds the business rules of the video service.
package services

import "errors"

var (
	ErrInvalidToken    = errors.New("invalid or expired token")
	ErrBrandNotFound   = errors.New("brand not found")
	ErrProjectNotFound = errors.New("project not found")
	ErrVersionNotFound = errors.New("version not found")
	ErrForbidden       = errors.New("your role on this brand does not allow this")
	ErrVersionConflict = errors.New("the project was changed elsewhere")
	ErrExportNotFound  = errors.New("export not found")
	// ErrExportUnfinished means the project already has an export that is
	// not finished.
	ErrExportUnfinished = errors.New("this video is already being exported")
	ErrExportNotWaiting = errors.New("the export does not take files any more")
	ErrExportNotDone    = errors.New("the export is not finished")
	ErrAlreadySaved     = errors.New("the export was already saved to the brand's files")
	ErrSourceNotFound   = errors.New("the export does not use this file")
	ErrSourceSize       = errors.New("the file is not the size the brands service announced")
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
