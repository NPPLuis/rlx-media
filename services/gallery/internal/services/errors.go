// Package services holds the business rules of the gallery service.
package services

import "errors"

var (
	ErrInvalidToken     = errors.New("invalid or expired token")
	ErrTemplateNotFound = errors.New("template not found")
	ErrDesignNotFound   = errors.New("design not found")
	ErrForbidden        = errors.New("you may not change this template")
	ErrAlreadyPublished = errors.New("this design is already published as a template")
	ErrPublishForbidden = errors.New("your role on this brand does not allow publishing")
)
