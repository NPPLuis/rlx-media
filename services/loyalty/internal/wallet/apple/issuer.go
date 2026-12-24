// Package apple makes loyalty cards for Apple Wallet, as signed store card
// passes, and tells phones that a card has changed. It follows
// https://developer.apple.com/documentation/walletpasses/building-a-pass and
// https://developer.apple.com/documentation/walletpasses/adding-a-web-service-to-update-passes.
package apple

import (
	"crypto"
	"crypto/tls"
	"crypto/x509"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"fmt"
	"slices"
	"time"
)

// Issuer signs passes of one type for one Apple Developer team.
type Issuer struct {
	passType, team string
	certificate    *x509.Certificate
	key            crypto.Signer
	// wwdr is Apple's intermediate certificate, which phones need to trust the
	// signature.
	wwdr *x509.Certificate
}

// userID is where Apple writes the pass type in a pass certificate.
var userID = asn1.ObjectIdentifier{0, 9, 2342, 19200300, 100, 1, 1}

// New makes an issuer from the pass type certificate, its private key and the
// Apple Worldwide Developer Relations certificate that issued it. Certificates
// may be PEM or the .cer files Apple offers for download; the key is PEM
// without a password. It checks that they all belong together, since a phone
// only says that a pass cannot be added.
func New(passType, team string, certificate, key, wwdr []byte) (*Issuer, error) {
	own, err := readCertificate(certificate)
	if err != nil {
		return nil, fmt.Errorf("apple: pass certificate: %w", err)
	}
	above, err := readCertificate(wwdr)
	if err != nil {
		return nil, fmt.Errorf("apple: WWDR certificate: %w", err)
	}
	signer, err := readKey(key)
	if err != nil {
		return nil, err
	}
	if public, ok := own.PublicKey.(interface{ Equal(crypto.PublicKey) bool }); !ok || !public.Equal(signer.Public()) {
		return nil, errors.New("apple: the private key is not the pass certificate's")
	}
	if err := own.CheckSignatureFrom(above); err != nil {
		return nil, errors.New("apple: the pass certificate was issued by another WWDR certificate than the one given")
	}
	for _, name := range own.Subject.Names {
		if name.Type.Equal(userID) && name.Value != passType {
			return nil, fmt.Errorf("apple: the certificate is for the pass type %v, not %s", name.Value, passType)
		}
	}
	if len(own.Subject.OrganizationalUnit) > 0 && !slices.Contains(own.Subject.OrganizationalUnit, team) {
		return nil, fmt.Errorf("apple: the certificate is for the team %v, not %s", own.Subject.OrganizationalUnit, team)
	}
	return &Issuer{passType: passType, team: team, certificate: own, key: signer, wwdr: above}, nil
}

// PassType is the type of the passes, which phones name in every request.
func (i *Issuer) PassType() string { return i.passType }

// Expires is when the pass certificate stops working. Cards already on phones
// stay there, but new cards and updates need a new certificate by then.
func (i *Issuer) Expires() time.Time { return i.certificate.NotAfter }

func (i *Issuer) tls() tls.Certificate {
	return tls.Certificate{Certificate: [][]byte{i.certificate.Raw, i.wwdr.Raw}, PrivateKey: i.key, Leaf: i.certificate}
}

func readCertificate(data []byte) (*x509.Certificate, error) {
	if block, _ := pem.Decode(data); block != nil {
		data = block.Bytes
	}
	certificate, err := x509.ParseCertificate(data)
	if err != nil {
		return nil, errors.New("not a certificate")
	}
	return certificate, nil
}

func readKey(data []byte) (crypto.Signer, error) {
	// The errors name no part of the file: it holds a secret.
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("apple: the private key is not a PEM file")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		if signer, ok := key.(crypto.Signer); ok {
			return signer, nil
		}
	}
	return nil, errors.New("apple: the private key cannot be read. It must have no password")
}
