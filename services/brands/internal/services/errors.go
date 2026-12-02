// Package services holds the business rules of the brands service.
package services

import "errors"

var (
	ErrInvalidToken         = errors.New("invalid or expired token")
	ErrBrandNotFound        = errors.New("brand not found")
	ErrForbidden            = errors.New("your role on this brand does not allow this")
	ErrResourceNotFound     = errors.New("resource not found")
	ErrLogoNotFound         = errors.New("the brand has no logo")
	ErrCollaboratorNotFound = errors.New("collaborator not found")
	ErrUserNotFound         = errors.New("no account has this email")
	ErrAlreadyCollaborator  = errors.New("this person is already a collaborator on the brand")
	ErrOwnerImmutable       = errors.New("the owner of a brand cannot be changed or removed")
	ErrFileTooLarge         = errors.New("the file is too large")
	ErrUnsupportedFile      = errors.New("the file type is not supported")
	ErrEmptyFile            = errors.New("the file is empty")
)
