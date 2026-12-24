package apple

import (
	"archive/zip"
	"bytes"
	"crypto/sha1"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/smallstep/pkcs7"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/band"
)

// ContentType is what a pass has to be served as.
const ContentType = "application/vnd.apple.pkpass"

// Card is one customer's card.
type Card struct {
	// Serial names the card. A pass with the serial of one already on the phone
	// takes its place.
	Serial string
	// ServiceURL is where the phone registers for updates and fetches them,
	// proving itself with Token. Neither can change once the card is on a phone.
	ServiceURL, Token string
	// Brand is written next to the logo, and Description is what VoiceOver says
	// for the card.
	Brand, Description string
	// Colors are #rrggbb.
	Background, Text, Label string
	// Scan is what the QR code holds, and Code what is written under it.
	Scan, Code string
	// Stamps go in the card's top corner. Rewards and Customer share the row
	// under the strip.
	Stamps, Rewards, Customer Field
	// Back is the text on the back: the terms, the contact and the links.
	Back []Field
	// Images are PNG files under the names Apple gives them, such as
	// "strip@2x.png". A pass without an "icon.png" does not open.
	Images map[string][]byte
	// Deleted cards stay on the phone, marked as no longer valid.
	Deleted bool
}

// Field is a value with the word above it. Change is what the phone says when
// an update brings another value, with %@ where that goes; without it the
// value changes silently.
type Field struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Value  string `json:"value"`
	Change string `json:"changeMessage,omitempty"`
}

// Pass returns the card as a signed .pkpass file.
func (i *Issuer) Pass(card Card) ([]byte, error) {
	if len(card.Images["icon.png"]) == 0 {
		return nil, errors.New("apple: the card has no icon.png")
	}
	description, err := i.describe(card)
	if err != nil {
		return nil, err
	}
	files := maps.Clone(card.Images)
	files["pass.json"] = description

	hashes := make(map[string]string, len(files))
	for name, content := range files {
		// The format asks for SHA-1. What vouches for the pass is the signature.
		sum := sha1.Sum(content)
		hashes[name] = hex.EncodeToString(sum[:])
	}
	manifest, err := json.Marshal(hashes)
	if err != nil {
		return nil, err
	}
	signature, err := i.sign(manifest)
	if err != nil {
		return nil, fmt.Errorf("apple: sign the pass: %w", err)
	}
	files["manifest.json"], files["signature"] = manifest, signature

	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	now := time.Now().UTC()
	for _, name := range slices.Sorted(maps.Keys(files)) {
		file, err := archive.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: now})
		if err != nil {
			return nil, err
		}
		if _, err := file.Write(files[name]); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// sign makes a detached PKCS #7 signature with the certificate and the one
// above it.
func (i *Issuer) sign(content []byte) ([]byte, error) {
	signed, err := pkcs7.NewSignedData(content)
	if err != nil {
		return nil, err
	}
	signed.SetDigestAlgorithm(pkcs7.OIDDigestAlgorithmSHA256)
	// The library adds the signing time, which Apple asks for.
	if err := signed.AddSignerChain(i.certificate, i.key, []*x509.Certificate{i.wwdr}, pkcs7.SignerInfoConfig{}); err != nil {
		return nil, err
	}
	signed.Detach()
	return signed.Finish()
}

// describe writes the pass.json file. See
// https://developer.apple.com/documentation/walletpasses/pass.
func (i *Issuer) describe(card Card) ([]byte, error) {
	var colors [3]string
	for n, hex := range []string{card.Background, card.Text, card.Label} {
		c, err := band.Hex(hex)
		if err != nil {
			return nil, err
		}
		colors[n] = fmt.Sprintf("rgb(%d, %d, %d)", c.R, c.G, c.B)
	}
	type barcode struct {
		Format   string `json:"format"`
		Message  string `json:"message"`
		Encoding string `json:"messageEncoding"`
		AltText  string `json:"altText"`
	}
	type storeCard struct {
		Header    []Field `json:"headerFields"`
		Secondary []Field `json:"secondaryFields"`
		Auxiliary []Field `json:"auxiliaryFields"`
		Back      []Field `json:"backFields"`
	}
	return json.Marshal(struct {
		FormatVersion int       `json:"formatVersion"`
		PassType      string    `json:"passTypeIdentifier"`
		Team          string    `json:"teamIdentifier"`
		Serial        string    `json:"serialNumber"`
		ServiceURL    string    `json:"webServiceURL"`
		Token         string    `json:"authenticationToken"`
		Organization  string    `json:"organizationName"`
		Description   string    `json:"description"`
		LogoText      string    `json:"logoText"`
		Background    string    `json:"backgroundColor"`
		Foreground    string    `json:"foregroundColor"`
		Label         string    `json:"labelColor"`
		Barcodes      []barcode `json:"barcodes"`
		Voided        bool      `json:"voided,omitempty"`
		StoreCard     storeCard `json:"storeCard"`
	}{
		FormatVersion: 1, PassType: i.passType, Team: i.team, Serial: card.Serial,
		ServiceURL: card.ServiceURL, Token: card.Token,
		Organization: card.Brand, Description: card.Description, LogoText: card.Brand,
		Background: colors[0], Foreground: colors[1], Label: colors[2],
		Barcodes: []barcode{{Format: "PKBarcodeFormatQR", Message: card.Scan, Encoding: "iso-8859-1", AltText: card.Code}},
		Voided:   card.Deleted,
		// No primary field: Wallet writes it over the strip, on the stamps.
		StoreCard: storeCard{
			Header: []Field{card.Stamps}, Secondary: []Field{card.Rewards}, Auxiliary: []Field{card.Customer},
			Back: append([]Field{}, card.Back...),
		},
	})
}
