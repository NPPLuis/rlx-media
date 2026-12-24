// Package services holds the business rules of the loyalty service.
package services

import "errors"

var (
	ErrInvalidToken    = errors.New("invalid or expired token")
	ErrBrandNotFound   = errors.New("brand not found")
	ErrProgramNotFound = errors.New("loyalty program not found")
	ErrCardNotFound    = errors.New("card not found")
	ErrEventNotFound   = errors.New("action not found")
	ErrRewardNotFound  = errors.New("the card has no such unused reward")
	// ErrImageNotFound means the brand did not give its card that image.
	ErrImageNotFound = errors.New("image not found")
	// ErrPictureNotFound means a card has no picture with that name.
	ErrPictureNotFound = errors.New("picture not found")
	ErrImageTooLarge   = errors.New("the image is too large")
	ErrNotPNG          = errors.New("the image is not a PNG file")
	ErrForbidden       = errors.New("your role on this brand does not allow this")
	// ErrNotYours refuses a phone of the team that undoes what someone else did.
	ErrNotYours = errors.New("a phone of the team can only undo what it did itself")
	// ErrInviteNotFound means that the link of a phone was used, ran out or
	// never was one.
	ErrInviteNotFound  = errors.New("this link does not work any more")
	ErrDeviceNotFound  = errors.New("phone not found")
	ErrTooManyDevices  = errors.New("the brand has too many phones, remove one first")
	ErrVersionConflict = errors.New("the loyalty program was changed elsewhere")
	// ErrBackToDraft refuses to hide a program customers may have cards of.
	ErrBackToDraft = errors.New("a program that was active cannot go back to draft")
	// ErrProgramNotActive refuses new cards and stamps outside StatusActive.
	ErrProgramNotActive = errors.New("the loyalty program is not active")
	ErrDailyLimit       = errors.New("the card cannot get this many stamps today")
	ErrNoReward         = errors.New("the card has no unused reward")
	ErrAlreadyUndone    = errors.New("the action was already undone")
	ErrUndoExpired      = errors.New("the action is too old to be undone")
	ErrNotLatest        = errors.New("only the latest action on a card can be undone")
	// ErrIdempotencyConflict means a key came back with another request.
	ErrIdempotencyConflict = errors.New("the idempotency key was already used for something else")
	ErrTooManyCards        = errors.New("too many new cards were made from this connection, try again in an hour")
	ErrTooManyLookups      = errors.New("too many unknown card codes, try again in a few minutes")
	// ErrWalletNotConfigured means the service has no keys for the wallet.
	ErrWalletNotConfigured = errors.New("this wallet is not configured")
	// ErrWalletUnavailable means the wallet may take the card a little later.
	ErrWalletUnavailable = errors.New("the wallet cannot be reached, try again in a moment")
	ErrWalletRefused     = errors.New("the wallet did not take the card")
	ErrTooManySaves      = errors.New("this card was added to the wallet too often, try again in a few minutes")
	// ErrNotApplePass refuses a request of Apple Wallet that does not prove it
	// comes from the card it names.
	ErrNotApplePass = errors.New("the request does not come from this card")
)
