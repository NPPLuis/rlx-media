package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"time"
)

// apiError is an error response from one of the services.
type apiError struct {
	Status  int
	Code    string
	Message string
	Fields  map[string]string
}

func (e *apiError) Error() string {
	msg := fmt.Sprintf("%d %s: %s", e.Status, e.Code, e.Message)
	if len(e.Fields) > 0 {
		msg += fmt.Sprintf(" %v", e.Fields)
	}
	return msg
}

// hasStatus reports whether err is an API error with the given status.
func hasStatus(err error, status int) bool {
	var apiErr *apiError
	return errors.As(err, &apiErr) && apiErr.Status == status
}

// hasCode reports whether err is an API error with the given error code.
func hasCode(err error, code string) bool {
	var apiErr *apiError
	return errors.As(err, &apiErr) && apiErr.Code == code
}

// client calls one service, optionally as a signed-in account.
type client struct {
	http  *http.Client
	base  string
	token string
	// key identifies one request, so the service carries it out once.
	key string
}

func newClient(base string) *client {
	return &client{http: &http.Client{Timeout: 30 * time.Second}, base: base}
}

// as returns a copy of the client that sends the given access token.
func (c *client) as(token string) *client {
	copy := *c
	copy.token = token
	return &copy
}

// once returns a copy of the client for a single request that must not be
// carried out twice.
func (c *client) once() *client {
	copy := *c
	copy.key = newUUID()
	return &copy
}

// json sends body as JSON (when not nil) and decodes the response into out
// (when not nil). A *[]byte gets the response as it is.
func (c *client) json(ctx context.Context, method, path string, body, out any) error {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, reader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.send(req, out)
}

// upload sends one file as the multipart field "file".
func (c *client) upload(ctx context.Context, method, path, name string, content []byte, out any) error {
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	part, err := form.CreateFormFile("file", name)
	if err != nil {
		return err
	}
	if _, err := part.Write(content); err != nil {
		return err
	}
	if err := form.Close(); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	return c.send(req, out)
}

func (c *client) send(req *http.Request, out any) error {
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.key != "" {
		req.Header.Set("Idempotency-Key", c.key)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		var body struct {
			Error struct {
				Code    string            `json:"code"`
				Message string            `json:"message"`
				Fields  map[string]string `json:"fields"`
			} `json:"error"`
		}
		_ = json.Unmarshal(raw, &body)
		return &apiError{Status: res.StatusCode, Code: body.Error.Code, Message: body.Error.Message, Fields: body.Error.Fields}
	}
	if file, ok := out.(*[]byte); ok {
		*file = raw
		return nil
	}
	if out == nil || len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, out)
}

// newUUID returns a random UUID, version 4.
func newUUID() string {
	var b [16]byte
	rand.Read(b[:]) // never fails
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// query builds "?q=...&per_page=100" for list endpoints.
func query(q string) string {
	v := url.Values{}
	if q != "" {
		v.Set("q", q)
	}
	v.Set("per_page", "100")
	return "?" + v.Encode()
}

// waitFor retries fn while it fails with a 404. The brands, designs and loyalty
// services learn about new accounts and memberships from Kafka events, so a
// request made right after the change can be refused until the event lands.
func waitFor(ctx context.Context, timeout time.Duration, fn func() error) error {
	deadline := time.Now().Add(timeout)
	for {
		err := fn()
		if err == nil || !hasStatus(err, http.StatusNotFound) || time.Now().After(deadline) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}
