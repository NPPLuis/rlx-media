// Package services holds the business rules of the auth service.
package services

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid or expired token")
	ErrEmailTaken         = errors.New("email is already registered")
	ErrUserNotFound       = errors.New("user not found")
	ErrWrongPassword      = errors.New("current password is incorrect")
	ErrLastAdmin          = errors.New("the last administrator cannot be removed or demoted")
	ErrCannotFollowSelf   = errors.New("you cannot follow yourself")
	ErrFollowNotFound     = errors.New("follow not found")
	ErrProfilePrivate     = errors.New("this profile is private")
)
