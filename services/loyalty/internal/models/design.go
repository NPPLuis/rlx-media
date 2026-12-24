package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// DocumentVersion is the shape of the Style and Texts documents this service
// writes. A later shape gets a new number, so older rows can be told apart.
const DocumentVersion = 1

// Style is how a program's card looks. It is stored as JSON and is also the
// shape the API takes, so the rules of each field are its binding tags.
type Style struct {
	Version int `json:"version" binding:"required,eq=1"`
	// The colors, as #rrggbb. Overlay lies over the background of the band
	// of stamps.
	Background string `json:"background" binding:"required,color"`
	Text       string `json:"text" binding:"required,color"`
	Label      string `json:"label" binding:"required,color"`
	Stamp      string `json:"stamp" binding:"required,color"`
	Empty      string `json:"empty" binding:"required,color"`
	Overlay    string `json:"overlay" binding:"required,color"`
	// OverlayOpacity is a percentage: 0 leaves the background as it is.
	OverlayOpacity int `json:"overlay_opacity" binding:"min=0,max=100"`
	// LogoBackground is behind a logo with see-through parts, so a logo in the
	// card's own color can still be seen on it.
	LogoBackground string `json:"logo_background" binding:"required,color"`
	// Backdrop is what the stamps stand on: the card's color, or the brand's
	// image under the overlay.
	Backdrop string `json:"backdrop" binding:"required,oneof=color image"`
	// StampMark is what a stamp shows: Icon, the card's logo or the brand's
	// own image.
	StampMark string `json:"stamp_mark" binding:"required,oneof=icon logo image"`
	Icon      string `json:"icon" binding:"required,icon"`
	// Shape is the outline of the place of a stamp.
	Shape string `json:"shape" binding:"required,oneof=circle rounded square none"`
	// EmptySlot is what a place without a stamp shows: its outline, a faded
	// stamp or the brand's own image.
	EmptySlot string `json:"empty_slot" binding:"required,oneof=outline faded image"`
	// Rows, Align and Size lay the stamps out. Size is a percentage of the
	// largest that fits.
	Rows  string `json:"rows" binding:"required,oneof=auto one two"`
	Align string `json:"align" binding:"required,oneof=left center right"`
	Size  int    `json:"size" binding:"required,min=50,max=100"`
}

// Value implements driver.Valuer.
func (s Style) Value() (driver.Value, error) { return toJSON(s) }

// Scan implements sql.Scanner.
func (s *Style) Scan(src any) error { return fromJSON(src, s) }

// Texts are the words of a program's card besides its name and reward.
type Texts struct {
	Version      int    `json:"version" binding:"required,eq=1"`
	StampsLabel  string `json:"stamps_label" binding:"required,notblank,oneline,max=20"`
	RewardsLabel string `json:"rewards_label" binding:"required,notblank,oneline,max=20"`
	// RewardMessage tells the customer they have earned a reward.
	RewardMessage string `json:"reward_message" binding:"required,notblank,oneline,max=120"`
	Terms         string `json:"terms" binding:"max=2000,plaintext"`
	Contact       string `json:"contact" binding:"max=300,plaintext"`
	// Operator is who answers for the customers' data and how to reach them,
	// for the page that says what is kept.
	Operator string `json:"operator" binding:"max=300,plaintext"`
	Links    []Link `json:"links" binding:"max=5,dive"`
}

// Link is an address shown on the card, for example the brand's website.
type Link struct {
	Label string `json:"label" binding:"required,notblank,oneline,max=40"`
	URL   string `json:"url" binding:"required,http_url,max=500"`
}

// Value implements driver.Valuer.
func (t Texts) Value() (driver.Value, error) { return toJSON(t) }

// Scan implements sql.Scanner.
func (t *Texts) Scan(src any) error { return fromJSON(src, t) }

func toJSON(v any) (driver.Value, error) {
	b, err := json.Marshal(v)
	return string(b), err
}

func fromJSON(src, dst any) error {
	switch v := src.(type) {
	case []byte:
		return json.Unmarshal(v, dst)
	case string:
		return json.Unmarshal([]byte(v), dst)
	}
	return fmt.Errorf("a jsonb column cannot hold %T", src)
}
