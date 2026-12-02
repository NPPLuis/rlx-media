// Package services holds the business rules of the AI service.
package services

import "errors"

var (
	ErrInvalidToken  = errors.New("invalid or expired token")
	ErrBrandNotFound = errors.New("brand not found")
	ErrJobNotFound   = errors.New("job not found")
	ErrForbidden     = errors.New("your role on this brand does not allow this")
	// ErrNotConfigured means no provider is configured for the kind of
	// generation asked for.
	ErrNotConfigured = errors.New("this kind of generation is not configured")
	ErrJobNotDone    = errors.New("the job is not finished")
	ErrAlreadySaved  = errors.New("the result was already saved to the brand's files")
	// ErrJobNotWaiting means a file was handed over for a job that is not
	// waiting for one.
	ErrJobNotWaiting = errors.New("the job is not waiting for its file")
	// ErrInvalid is wrapped by ValidationError.
	ErrInvalid = errors.New("some fields are invalid")
)

// ValidationError lists what is wrong with a request, keyed by field.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return ErrInvalid.Error() }

// Is lets errors.Is match ErrInvalid.
func (e *ValidationError) Is(target error) bool { return target == ErrInvalid }
