package apple

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// pushAddress is Apple's production service, the only one that updates passes.
const pushAddress = "https://api.push.apple.com"

// ErrGone means that a phone takes no more notifications under this push token,
// so what is known about it can be deleted.
var ErrGone = errors.New("apple: the phone no longer takes notifications")

// Pusher tells phones to fetch a changed card. It is safe for concurrent use,
// and keeps one connection open for all of its requests, as Apple asks.
type Pusher struct {
	topic   string
	address string
	http    *http.Client
}

// Pusher returns a pusher that signs in with the certificate that signs the
// passes.
func (i *Issuer) Pusher() *Pusher {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{Certificates: []tls.Certificate{i.tls()}, MinVersion: tls.VersionTLS12},
		// Apple only speaks HTTP/2, which Go leaves out once TLS is configured.
		ForceAttemptHTTP2: true,
		IdleConnTimeout:   time.Hour,
	}
	return &Pusher{topic: i.passType, address: pushAddress, http: &http.Client{Transport: transport, Timeout: 30 * time.Second}}
}

// PushError is a notification that Apple refused.
type PushError struct {
	Status int
	Reason string
}

func (e *PushError) Error() string { return fmt.Sprintf("apple: push: %d %s", e.Status, e.Reason) }

// Push asks the phone behind a push token to fetch its changed cards. The
// notification says nothing itself; the phone shows a card's Change texts.
func (p *Pusher) Push(ctx context.Context, token string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.address+"/3/device/"+url.PathEscape(token), strings.NewReader("{}"))
	if err != nil {
		return err
	}
	request.Header.Set("apns-topic", p.topic)
	// Apple does not document the type for passes. A developer reports on its
	// forums that they update with this one; check it on a real iPhone.
	request.Header.Set("apns-push-type", "alert")
	response, err := p.http.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<16))
	if err != nil {
		return err
	}
	if response.StatusCode == http.StatusOK {
		return nil
	}
	var answer struct{ Reason string }
	_ = json.Unmarshal(body, &answer) // a proxy may answer in something else
	if response.StatusCode == http.StatusGone || answer.Reason == "BadDeviceToken" {
		return ErrGone
	}
	return &PushError{Status: response.StatusCode, Reason: answer.Reason}
}

// Temporary tells whether a notification that failed may pass if it is sent
// again later: Apple was busy, had a problem of its own or could not be
// reached.
func Temporary(err error) bool {
	var refused *PushError
	if errors.As(err, &refused) {
		return refused.Status == http.StatusTooManyRequests || refused.Status >= 500
	}
	return err != nil && !errors.Is(err, ErrGone)
}
