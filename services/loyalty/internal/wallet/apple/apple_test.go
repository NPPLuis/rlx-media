package apple

import (
	"archive/zip"
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/smallstep/pkcs7"
)

const (
	passType = "pass.com.example.loyalty"
	team     = "A1B2C3D4E5"
)

// authority stands in for Apple: a root, the WWDR certificate under it and a
// pass certificate made the way Apple makes them.
type authority struct {
	root           *x509.Certificate
	wwdr, pass     []byte // DER
	key            []byte // PEM
	expires        time.Time
	unrelated, old []byte // PEM key, DER certificate of another WWDR
}

var apple = sync.OnceValue(func() authority {
	must := func(err error) {
		if err != nil {
			panic(err)
		}
	}
	serial := int64(0)
	make := func(name pkix.Name, ca bool, public crypto.PublicKey, parent *x509.Certificate, parentKey crypto.Signer) *x509.Certificate {
		serial++
		template := &x509.Certificate{
			SerialNumber: big.NewInt(serial), Subject: name, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(365 * 24 * time.Hour),
			KeyUsage: x509.KeyUsageDigitalSignature, BasicConstraintsValid: true, IsCA: ca,
		}
		if ca {
			template.KeyUsage = x509.KeyUsageCertSign
		}
		if parent == nil {
			parent = template
		}
		der, err := x509.CreateCertificate(rand.Reader, template, parent, public, parentKey)
		must(err)
		out, err := x509.ParseCertificate(der)
		must(err)
		return out
	}
	newKey := func() *ecdsa.PrivateKey {
		k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		must(err)
		return k
	}
	rootKey, wwdrKey := newKey(), newKey()
	passKey, err := rsa.GenerateKey(rand.Reader, 2048)
	must(err)
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	must(err)
	pkcs8 := func(k any) []byte {
		der, err := x509.MarshalPKCS8PrivateKey(k)
		must(err)
		return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	}

	root := make(pkix.Name{CommonName: "Test Root CA"}, true, rootKey.Public(), nil, rootKey)
	wwdr := make(pkix.Name{CommonName: "Test Worldwide Developer Relations"}, true, wwdrKey.Public(), root, rootKey)
	oldKey := newKey()
	old := make(pkix.Name{CommonName: "Test Worldwide Developer Relations"}, true, oldKey.Public(), root, rootKey)
	pass := make(pkix.Name{
		CommonName: "Pass Type ID: " + passType, OrganizationalUnit: []string{team}, Organization: []string{"Northwind"},
		ExtraNames: []pkix.AttributeTypeAndValue{{Type: userID, Value: passType}},
	}, false, passKey.Public(), wwdr, wwdrKey)
	return authority{
		root: root, wwdr: wwdr.Raw, pass: pass.Raw, key: pkcs8(passKey), expires: pass.NotAfter, unrelated: pkcs8(other), old: old.Raw,
	}
})

func issuer(t *testing.T) *Issuer {
	t.Helper()
	a := apple()
	i, err := New(passType, team, a.pass, a.key, a.wwdr)
	if err != nil {
		t.Fatal(err)
	}
	return i
}

func card() Card {
	return Card{
		Serial: "0193a000-0000-7000-8000-000000000001", ServiceURL: "https://cards.example.com/wallet/apple", Token: "0123456789abcdef0123456789abcdef",
		Brand: "Northwind Coffee", Description: "Card de fidelitate Northwind Coffee",
		Background: "#3b2417", Text: "#ffffff", Label: "#cec8c5", Scan: "RLX:K7MP3XQA", Code: "K7MP3XQA",
		Stamps:   Field{Key: "stamps", Label: "Ștampile", Value: "5/8"},
		Rewards:  Field{Key: "rewards", Label: "Premii", Value: "1", Change: "Ai câștigat un premiu. Premii: %@"},
		Customer: Field{Key: "customer", Label: "Nume", Value: "Ana"},
		Back:     []Field{{Key: "terms", Label: "Termeni", Value: "O cafea la 8 ștampile"}},
		Images:   map[string][]byte{"icon.png": []byte("icon"), "icon@2x.png": []byte("icon 2"), "strip@3x.png": []byte("strip")},
	}
}

func unzip(t *testing.T, file []byte) map[string][]byte {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, f := range archive.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		if out[f.Name], err = io.ReadAll(r); err != nil {
			t.Fatal(err)
		}
		r.Close()
	}
	return out
}

func TestPass(t *testing.T) {
	c := card()
	file, err := issuer(t).Pass(c)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Images) != 3 {
		t.Error("the card's own images were changed")
	}
	files := unzip(t, file)

	var got, want any
	if err := json.Unmarshal(files["pass.json"], &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{
		"formatVersion": 1, "passTypeIdentifier": "pass.com.example.loyalty", "teamIdentifier": "A1B2C3D4E5",
		"serialNumber": "0193a000-0000-7000-8000-000000000001",
		"webServiceURL": "https://cards.example.com/wallet/apple", "authenticationToken": "0123456789abcdef0123456789abcdef",
		"organizationName": "Northwind Coffee", "description": "Card de fidelitate Northwind Coffee", "logoText": "Northwind Coffee",
		"backgroundColor": "rgb(59, 36, 23)", "foregroundColor": "rgb(255, 255, 255)", "labelColor": "rgb(206, 200, 197)",
		"barcodes": [{"format": "PKBarcodeFormatQR", "message": "RLX:K7MP3XQA", "messageEncoding": "iso-8859-1", "altText": "K7MP3XQA"}],
		"storeCard": {
			"headerFields": [{"key": "stamps", "label": "Ștampile", "value": "5/8"}],
			"secondaryFields": [{"key": "rewards", "label": "Premii", "value": "1", "changeMessage": "Ai câștigat un premiu. Premii: %@"}],
			"auxiliaryFields": [{"key": "customer", "label": "Nume", "value": "Ana"}],
			"backFields": [{"key": "terms", "label": "Termeni", "value": "O cafea la 8 ștampile"}]}}`), &want); err != nil {
		t.Fatal(err)
	}
	g, _ := json.MarshalIndent(got, "", " ")
	w, _ := json.MarshalIndent(want, "", " ")
	if !bytes.Equal(g, w) {
		t.Errorf("pass.json is %s\nwant %s", g, w)
	}

	// Every file but the two that vouch for the others is in the manifest.
	var manifest map[string]string
	if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil {
		t.Fatal(err)
	}
	if len(manifest) != len(files)-2 || len(files) != 6 {
		t.Errorf("%d files, %d of them in the manifest", len(files), len(manifest))
	}
	for name, hash := range manifest {
		if sum := sha1.Sum(files[name]); hex.EncodeToString(sum[:]) != hash {
			t.Errorf("%s does not match its hash", name)
		}
	}

	// A phone knows the root, and gets the rest from the signature.
	signature, err := pkcs7.Parse(files["signature"])
	if err != nil {
		t.Fatal(err)
	}
	if len(signature.Content) != 0 {
		t.Error("the signature is not detached")
	}
	if len(signature.Certificates) != 2 {
		t.Errorf("%d certificates in the signature, want the pass's and Apple's", len(signature.Certificates))
	}
	var signed time.Time
	if err := signature.UnmarshalSignedAttribute(pkcs7.OIDAttributeSigningTime, &signed); err != nil || time.Since(signed) > time.Minute {
		t.Errorf("signing time %v, %v", signed, err)
	}
	trusted := x509.NewCertPool()
	trusted.AddCert(apple().root)
	signature.Content = files["manifest.json"]
	if err := signature.VerifyWithChain(trusted); err != nil {
		t.Errorf("signature: %v", err)
	}
	signature.Content = append(bytes.Clone(files["manifest.json"]), ' ')
	if signature.VerifyWithChain(trusted) == nil {
		t.Error("a changed manifest passes for signed")
	}
}

func TestDeletedCardIsVoided(t *testing.T) {
	c := card()
	c.Deleted = true
	file, err := issuer(t).Pass(c)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(unzip(t, file)["pass.json"]), `"voided":true`) {
		t.Error("the pass is not voided")
	}
}

func TestPassRefusesWhatNoPhoneOpens(t *testing.T) {
	noIcon, badColor := card(), card()
	delete(noIcon.Images, "icon.png")
	badColor.Label = "white"
	for name, c := range map[string]Card{"no icon": noIcon, "a color that is not one": badColor} {
		if _, err := issuer(t).Pass(c); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestNew(t *testing.T) {
	a := apple()
	asPEM := func(der []byte) []byte { return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}) }
	tests := []struct {
		name, passType, team   string
		certificate, key, wwdr []byte
		want                   string
	}{
		{"files as Apple offers them", passType, team, a.pass, a.key, a.wwdr, ""},
		{"certificates as PEM", passType, team, asPEM(a.pass), a.key, asPEM(a.wwdr), ""},
		{"another pass type", "pass.com.example.tickets", team, a.pass, a.key, a.wwdr, "is for the pass type pass.com.example.loyalty"},
		{"another team", passType, "ZZZZZZZZZZ", a.pass, a.key, a.wwdr, "is for the team"},
		{"another key", passType, team, a.pass, a.unrelated, a.wwdr, "private key is not the pass certificate's"},
		{"an older WWDR certificate", passType, team, a.pass, a.key, a.old, "issued by another WWDR certificate"},
		{"no certificate", passType, team, nil, a.key, a.wwdr, "pass certificate: not a certificate"},
		{"no WWDR certificate", passType, team, a.pass, a.key, []byte("hello"), "WWDR certificate: not a certificate"},
		{"a key that is not PEM", passType, team, a.pass, []byte("top secret"), a.wwdr, "not a PEM file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i, err := New(tt.passType, tt.team, tt.certificate, tt.key, tt.wwdr)
			switch {
			case tt.want == "" && err != nil:
				t.Fatal(err)
			case tt.want == "" && !i.Expires().Equal(a.expires):
				t.Errorf("expires %v, want %v", i.Expires(), a.expires)
			case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)):
				t.Errorf("error %v, want %q", err, tt.want)
			case err != nil && strings.Contains(err.Error(), "secret"):
				t.Errorf("the error gives away the key: %v", err)
			}
		})
	}
}

func TestPush(t *testing.T) {
	const token = "00fc13adff785122b4ad28809a3420982341241421348097878e577c991de8f0"
	status, answer := http.StatusOK, ""
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.ProtoMajor != 2 || r.Method != http.MethodPost || r.URL.Path != "/3/device/"+token || string(body) != "{}" {
			t.Errorf("%s %s %s with %q", r.Proto, r.Method, r.URL.Path, body)
		}
		if r.Header.Get("apns-topic") != passType || r.Header.Get("apns-push-type") != "alert" {
			t.Errorf("headers %v", r.Header)
		}
		if certificates := r.TLS.PeerCertificates; len(certificates) == 0 || certificates[0].Subject.CommonName != "Pass Type ID: "+passType {
			t.Error("the pass certificate was not presented")
		}
		w.WriteHeader(status)
		io.WriteString(w, answer)
	}))
	server.EnableHTTP2 = true
	server.TLS = &tls.Config{ClientAuth: tls.RequireAnyClientCert}
	server.StartTLS()
	t.Cleanup(server.Close)

	pusher := issuer(t).Pusher()
	if pusher.address != "https://api.push.apple.com" {
		t.Errorf("address %s", pusher.address)
	}
	pusher.address = server.URL
	pusher.http.Transport.(*http.Transport).TLSClientConfig.RootCAs = server.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs

	tests := []struct {
		name            string
		status          int
		answer          string
		gone, temporary bool
	}{
		{"delivered", http.StatusOK, "", false, false},
		{"card taken off the phone", http.StatusGone, `{"reason": "Unregistered", "timestamp": 1351981923000}`, true, false},
		{"a token Apple does not know", http.StatusBadRequest, `{"reason": "BadDeviceToken"}`, true, false},
		// All phones would answer this after a mistake in the configuration, so they are kept.
		{"a token for another pass type", http.StatusBadRequest, `{"reason": "DeviceTokenNotForTopic"}`, false, false},
		{"a withdrawn certificate", http.StatusForbidden, `{"reason": "BadCertificate"}`, false, false},
		{"too many", http.StatusTooManyRequests, `{"reason": "TooManyRequests"}`, false, true},
		{"Apple is down", http.StatusServiceUnavailable, `<html>`, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, answer = tt.status, tt.answer
			err := pusher.Push(t.Context(), token)
			if (err == nil) != (tt.status == http.StatusOK) || errors.Is(err, ErrGone) != tt.gone || Temporary(err) != tt.temporary {
				t.Errorf("error %v, gone %v, temporary %v", err, errors.Is(err, ErrGone), Temporary(err))
			}
		})
	}
	server.Close()
	if err := pusher.Push(t.Context(), token); err == nil || !Temporary(err) {
		t.Errorf("without a connection: %v, want a temporary error", err)
	}
}
