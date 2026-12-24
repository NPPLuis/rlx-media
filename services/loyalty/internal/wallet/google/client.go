// Package google keeps loyalty cards in Google Wallet, as one loyalty class
// for a brand's program and one loyalty object for each card. It follows the
// reference at https://developers.google.com/wallet/reference/rest/v1/loyaltyclass
// and https://developers.google.com/wallet/reference/rest/v1/loyaltyobject.
//
// Google allows an issuer 20 requests a second, so one worker sending its
// requests one after another stays within the limit.
package google

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	apiAddress   = "https://walletobjects.googleapis.com/walletobjects/v1"
	tokenAddress = "https://oauth2.googleapis.com/token"
	scope        = "https://www.googleapis.com/auth/wallet_object.issuer"
)

// Client talks to the Google Wallet API as one issuer. It is safe for
// concurrent use.
type Client struct {
	issuer string
	email  string
	keyID  string
	key    *rsa.PrivateKey
	http   *http.Client

	// Replaced in tests.
	api, tokens string
	now         func() time.Time

	mu      sync.Mutex
	token   string
	expires time.Time
}

// New makes a client from the issuer's ID and the key file of a service
// account that may use it.
func New(issuer string, keyFile []byte, client *http.Client) (*Client, error) {
	if issuer == "" || strings.Trim(issuer, "0123456789") != "" {
		return nil, errors.New("google: the issuer ID is not a number")
	}
	var account struct {
		Type  string `json:"type"`
		Email string `json:"client_email"`
		KeyID string `json:"private_key_id"`
		Key   string `json:"private_key"`
	}
	// The errors name no part of the file: it holds a secret.
	if err := json.Unmarshal(keyFile, &account); err != nil || account.Type != "service_account" || account.Email == "" {
		return nil, errors.New("google: the credentials are not the JSON key file of a service account")
	}
	key, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(account.Key))
	if err != nil {
		return nil, errors.New("google: the service account's private key cannot be read")
	}
	return &Client{
		issuer: issuer, email: account.Email, keyID: account.KeyID, key: key, http: client,
		api: apiAddress, tokens: tokenAddress, now: time.Now,
	}, nil
}

// Error is a request that Google answered with a refusal.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("google: %d: %s", e.Status, e.Message) }

// Temporary tells whether a request that failed may pass if it is sent again
// later: Google was busy, had a problem of its own or could not be reached. Any
// other refusal stays until someone changes something.
func Temporary(err error) bool {
	var refused *Error
	if errors.As(err, &refused) {
		return refused.Status == http.StatusTooManyRequests || refused.Status >= 500
	}
	return err != nil
}

// put replaces a resource, or creates it when Google does not have it yet.
func (c *Client) put(ctx context.Context, kind, id string, resource any) error {
	update := func() error { return c.send(ctx, http.MethodPut, kind+"/"+url.PathEscape(id), resource) }
	err := update()
	if status(err) != http.StatusNotFound {
		return err
	}
	err = c.send(ctx, http.MethodPost, kind, resource)
	if status(err) == http.StatusConflict {
		// It was created in the meantime.
		return update()
	}
	return err
}

func (c *Client) send(ctx context.Context, method, path string, resource any) error {
	body, err := json.Marshal(resource)
	if err != nil {
		return err
	}
	for retried := false; ; retried = true {
		token, err := c.accessToken(ctx)
		if err != nil {
			return err
		}
		request, err := http.NewRequestWithContext(ctx, method, c.api+"/"+path, bytes.NewReader(body))
		if err != nil {
			return err
		}
		request.Header.Set("Authorization", "Bearer "+token)
		request.Header.Set("Content-Type", "application/json")
		err = c.do(request, nil)
		if status(err) == http.StatusUnauthorized && !retried {
			// The token can be withdrawn before it expires. Ask for another, once.
			c.forget(token)
			continue
		}
		return err
	}
}

// accessToken returns a token for the API, asking for a new one a minute
// before the last expires. See
// https://developers.google.com/identity/protocols/oauth2/service-account.
func (c *Client) accessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	if c.token != "" && now.Before(c.expires.Add(-time.Minute)) {
		return c.token, nil
	}
	assertion, err := c.sign(jwt.MapClaims{
		"iss": c.email, "scope": scope, "aud": tokenAddress, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	})
	if err != nil {
		return "", err
	}
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {assertion}}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokens, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var answer struct {
		Token   string `json:"access_token"`
		Seconds int    `json:"expires_in"`
	}
	if err := c.do(request, &answer); err != nil {
		return "", err
	}
	if answer.Token == "" {
		return "", errors.New("google: the answer to the sign-in has no token")
	}
	c.token, c.expires = answer.Token, now.Add(time.Duration(answer.Seconds)*time.Second)
	return c.token, nil
}

// forget drops a token that was refused, unless another has taken its place.
func (c *Client) forget(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token == token {
		c.token = ""
	}
}

func (c *Client) sign(claims jwt.MapClaims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = c.keyID
	return token.SignedString(c.key)
}

// do sends a request and reads its answer into out, when that is not nil.
func (c *Client) do(request *http.Request, out any) error {
	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return err
	}
	if response.StatusCode >= 300 {
		return &Error{Status: response.StatusCode, Message: message(body)}
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(body, out)
}

// message finds what went wrong in an answer. The API and the sign-in word it
// differently, and a proxy in between may not answer in JSON at all.
func message(body []byte) string {
	var api struct {
		Error struct{ Message string }
	}
	if json.Unmarshal(body, &api) == nil && api.Error.Message != "" {
		return api.Error.Message
	}
	var signIn struct {
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	if json.Unmarshal(body, &signIn) == nil && signIn.Error != "" {
		return strings.TrimSuffix(signIn.Error+": "+signIn.Description, ": ")
	}
	return "no explanation"
}

// status is the HTTP status of a refusal, or 0 for any other error or none.
func status(err error) int {
	var refused *Error
	if errors.As(err, &refused) {
		return refused.Status
	}
	return 0
}
