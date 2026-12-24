package services

import "strconv"

// Addresses are those of the web app, where everyone outside the brand meets
// its cards. The web app has to serve the same paths.
type Addresses struct {
	public string
}

// NewAddresses makes the addresses under the web app's own, without a slash
// at the end.
func NewAddresses(public string) Addresses { return Addresses{public: public} }

// Join is where customers get a card. It is printed on posters.
func (a Addresses) Join(slug string) string { return a.public + "/join/" + slug }

// Invite is the link that makes a phone one of the team's.
func (a Addresses) Invite(code string) string { return a.public + "/scan/" + code }

// AppleService is what the requests of Apple Wallet for a card start with. It
// is written into every card there and cannot change later.
func (a Addresses) AppleService() string { return a.public + "/wallet/apple" }

// Picture is a picture of a program's cards as they look in a design version.
func (a Addresses) Picture(slug string, designVersion int, name string) string {
	return a.Join(slug) + "/images/" + strconv.Itoa(designVersion) + "/" + name
}
