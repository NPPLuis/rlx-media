package google

import (
	"context"
	"net/http"
	"net/url"

	"github.com/golang-jwt/jwt/v5"
)

// saveAddress is what a link that saves a card starts with.
const saveAddress = "https://pay.google.com/gp/v/save/"

// Program is what all cards of a brand share. Google keeps it as a loyalty
// class. The logo and the cards' pictures are addresses Google loads them from,
// so they have to be public. An address that does not change may keep showing
// an old picture.
type Program struct {
	ID string
	// Brand and Name may be cut after 20 characters on small screens.
	Brand, Name string
	// Language is the language of every text here, such as "ro".
	Language string
	LogoURL  string
	// Background is the card's color as #rrggbb. Google picks the text's.
	Background string
	// CustomerLabel is the word above the customer's name.
	CustomerLabel string
	Texts         []Text
	Links         []Link
}

// Text is a titled text in the card's details, such as the terms. The ID may
// hold letters, digits, dashes and underscores.
type Text struct{ ID, Title, Body string }

// Link is a link in the card's details.
type Link struct{ Label, URL string }

// Card is one customer's card. Google keeps it as a loyalty object.
type Card struct {
	ID, ProgramID string
	// Scan is what the QR code holds, and Code what is written under it.
	Scan, Code string
	Customer   string
	Stamps     Count
	Rewards    Count
	// PictureURL is the band with the stamps, and PictureText says the same in
	// words, in Language.
	PictureURL, PictureText, Language string
}

// Count is a value with the word above it. Labels may be cut after 9
// characters and values after 7.
type Count struct{ Label, Value string }

// PutProgram creates or updates a program. Its cards take the change without
// a notification.
func (c *Client) PutProgram(ctx context.Context, program Program) error {
	class := loyaltyClass{
		ID:               c.id(program.ID),
		IssuerName:       program.Brand,
		ProgramName:      program.Name,
		ProgramLogo:      picture(program.LogoURL, program.Brand, program.Language),
		BackgroundColor:  program.Background,
		AccountNameLabel: program.CustomerLabel,
		// Google approves it right away. A later change has to ask again.
		ReviewStatus: "UNDER_REVIEW",
		Holders:      "ONE_USER_ALL_DEVICES",
	}
	for _, text := range program.Texts {
		class.Texts = append(class.Texts, textModule{ID: text.ID, Header: text.Title, Body: text.Body})
	}
	if len(program.Links) > 0 {
		class.Links = &linksModule{}
		for _, link := range program.Links {
			class.Links.URIs = append(class.Links.URIs, uri{URI: link.URL, Description: link.Label})
		}
	}
	return c.put(ctx, "loyaltyClass", class.ID, class)
}

// PutCard creates or updates a card. Its program has to be there already. With
// notify, Google tells the customer if the number of stamps or rewards changed.
// It refuses more than three such updates of a card in 24 hours; the card is
// then updated without a notification.
func (c *Client) PutCard(ctx context.Context, card Card, notify bool) error {
	object := loyaltyObject{
		ID:                     c.id(card.ID),
		ClassID:                c.id(card.ProgramID),
		State:                  "ACTIVE",
		AccountName:            card.Customer,
		Barcode:                barcode{Type: "QR_CODE", Value: card.Scan, AlternateText: card.Code},
		LoyaltyPoints:          card.Stamps.points(),
		SecondaryLoyaltyPoints: card.Rewards.points(),
		HeroImage:              picture(card.PictureURL, card.PictureText, card.Language),
	}
	if notify {
		object.NotifyPreference = "NOTIFY_ON_UPDATE"
		if err := c.put(ctx, "loyaltyObject", object.ID, object); status(err) < 400 || status(err) >= 500 {
			return err
		}
		object.NotifyPreference = ""
	}
	return c.put(ctx, "loyaltyObject", object.ID, object)
}

// DeleteCard moves a card to the customer's expired passes and leaves nothing
// about the customer in it. Google keeps the rest: it has no way to delete one.
func (c *Client) DeleteCard(ctx context.Context, cardID, programID string) error {
	id := c.id(cardID)
	err := c.send(ctx, http.MethodPut, "loyaltyObject/"+url.PathEscape(id), struct {
		ID      string `json:"id"`
		ClassID string `json:"classId"`
		State   string `json:"state"`
	}{id, c.id(programID), "INACTIVE"})
	if status(err) == http.StatusNotFound {
		return nil // the customer never got as far as saving it
	}
	return err
}

// SaveURL returns the address of the "Add to Google Wallet" button for a card
// that PutCard has created. It holds only the card's ID, which keeps it well
// under the 1800 characters that every browser takes.
func (c *Client) SaveURL(cardID, programID string) (string, error) {
	token, err := c.sign(jwt.MapClaims{
		"iss": c.email, "aud": "google", "typ": "savetowallet", "iat": c.now().Unix(), "origins": []string{},
		"payload": map[string]any{
			"loyaltyObjects": []map[string]string{{"id": c.id(cardID), "classId": c.id(programID)}},
		},
	})
	if err != nil {
		return "", err
	}
	return saveAddress + token, nil
}

// id is how Google names something of ours.
func (c *Client) id(own string) string { return c.issuer + "." + own }

// The API's own types, with the fields used here.
type (
	loyaltyClass struct {
		ID               string       `json:"id"`
		IssuerName       string       `json:"issuerName"`
		ProgramName      string       `json:"programName"`
		ProgramLogo      image        `json:"programLogo"`
		BackgroundColor  string       `json:"hexBackgroundColor"`
		AccountNameLabel string       `json:"accountNameLabel,omitempty"`
		ReviewStatus     string       `json:"reviewStatus"`
		Holders          string       `json:"multipleDevicesAndHoldersAllowedStatus"`
		Texts            []textModule `json:"textModulesData,omitempty"`
		Links            *linksModule `json:"linksModuleData,omitempty"`
	}
	loyaltyObject struct {
		ID                     string  `json:"id"`
		ClassID                string  `json:"classId"`
		State                  string  `json:"state"`
		AccountName            string  `json:"accountName,omitempty"`
		Barcode                barcode `json:"barcode"`
		LoyaltyPoints          points  `json:"loyaltyPoints"`
		SecondaryLoyaltyPoints points  `json:"secondaryLoyaltyPoints"`
		HeroImage              image   `json:"heroImage"`
		NotifyPreference       string  `json:"notifyPreference,omitempty"`
	}
	barcode struct {
		Type          string `json:"type"`
		Value         string `json:"value"`
		AlternateText string `json:"alternateText"`
	}
	points struct {
		Label   string  `json:"label"`
		Balance balance `json:"balance"`
	}
	balance struct {
		String string `json:"string"`
	}
	textModule struct {
		ID     string `json:"id"`
		Header string `json:"header"`
		Body   string `json:"body"`
	}
	linksModule struct {
		URIs []uri `json:"uris"`
	}
	uri struct {
		URI         string `json:"uri"`
		Description string `json:"description,omitempty"`
	}
	image struct {
		SourceURI          uri             `json:"sourceUri"`
		ContentDescription localizedString `json:"contentDescription"`
	}
	localizedString struct {
		DefaultValue translatedString `json:"defaultValue"`
	}
	translatedString struct {
		Language string `json:"language"`
		Value    string `json:"value"`
	}
)

func picture(address, text, language string) image {
	return image{SourceURI: uri{URI: address}, ContentDescription: localizedString{translatedString{Language: language, Value: text}}}
}

func (c Count) points() points { return points{Label: c.Label, Balance: balance{c.Value}} }
