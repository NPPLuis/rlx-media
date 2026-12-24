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
	ErrFolderNotFound       = errors.New("folder not found")
	ErrFolderExists         = errors.New("a folder with this name is already there")
	ErrFolderCycle          = errors.New("a folder cannot be moved into itself or one of its subfolders")
	ErrFolderNotEmpty       = errors.New("the folder still holds files or folders")
	ErrInvalidName          = errors.New("the name is not valid")
	ErrInvalidTag           = errors.New("the tag is not valid")
	ErrTagNotFound          = errors.New("the file does not have this tag")
	ErrTooManyTags          = errors.New("a file can have at most 20 tags")
	ErrUnreadableMedia      = errors.New("the video or audio file cannot be read")
	ErrThumbnailNotFound    = errors.New("the file has no thumbnail")
	ErrNotAFont             = errors.New("the file is not a font of this brand")
)

// FontFileError says which entry of a brand's fonts names a file that is not
// a font of the brand. It wraps ErrNotAFont.
type FontFileError struct {
	Index int
}

func (e *FontFileError) Error() string { return ErrNotAFont.Error() }

func (e *FontFileError) Unwrap() error { return ErrNotAFont }
