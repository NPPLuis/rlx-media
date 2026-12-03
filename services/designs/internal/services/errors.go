// Package services holds the business rules of the designs service.
package services

import "errors"

var (
	ErrInvalidToken    = errors.New("invalid or expired token")
	ErrBrandNotFound   = errors.New("brand not found")
	ErrDesignNotFound  = errors.New("design not found")
	ErrVersionNotFound = errors.New("version not found")
	ErrForbidden       = errors.New("your role on this brand does not allow this")
	ErrVersionConflict = errors.New("the design was changed elsewhere")
)
