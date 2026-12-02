// Package mcpclient connects the assistant to the configured MCP servers
// over streamable HTTP: it keeps a session with each server, lists their
// tools under names Claude accepts (mcp__<server>__<tool>) and calls them.
//
// A server that cannot be reached does not stop the service: it is listed
// as unavailable, offers no tools, and is tried again at the next refresh
// or call.
package mcpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/config"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
)

// Prefix starts the name of every MCP tool offered to Claude, so they never
// clash with the editor's tools.
const Prefix = "mcp__"

// Limits of what a server may offer.
const (
	// MaxToolsPerServer caps the tools taken from one server.
	MaxToolsPerServer = 64
	// MaxDescriptionRunes caps a tool's description.
	MaxDescriptionRunes = 2048
	// MaxSchemaBytes caps a tool's input schema.
	MaxSchemaBytes = 32 << 10
	// MaxResultBytes caps a tool's result as Claude reads it.
	MaxResultBytes = 100 << 10
	// RefreshEvery is how often the servers' tools are listed again.
	RefreshEvery = 5 * time.Minute
	// RetryEvery is how often a server that could not be reached is tried
	// again.
	RetryEvery = 30 * time.Second
	// connectTimeout caps connecting to a server and listing its tools.
	connectTimeout = 20 * time.Second
)

// Reasons a server is unavailable or a call fails. They reach Claude and
// the person, so they say what happened without the server's internals.
const (
	reasonUnreachable = "could not be reached"
	reasonNoTool      = "No MCP tool by this name is available now."
	reasonCutOff      = "\n[The result was cut off at 100 KB.]"
	reasonEmpty       = "The tool returned nothing."
)

// codeRejectedByTransport is the JSON-RPC code the SDK gives a request that
// never reached the server.
const codeRejectedByTransport = -32005

// IsTool reports whether name is the name of an MCP tool.
func IsTool(name string) bool { return strings.HasPrefix(name, Prefix) }

// toolName is what the Claude API accepts as a tool name.
var toolName = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

// Tool is one tool of a server.
type Tool struct {
	// Name is the tool's name on its server.
	Name string `json:"name"`
	// FullName is the name Claude calls it by.
	FullName    string          `json:"full_name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"-"`
}

// Status is a server as the API lists it.
type Status struct {
	Name      string
	Connected bool
	// Error says why the server is unavailable.
	Error string
	// Skipped counts the tools left out because their names or schemas
	// cannot be offered to Claude.
	Skipped   int
	Tools     []Tool
	CheckedAt *time.Time
}

// Client holds the sessions with the configured servers.
type Client struct {
	client  *mcp.Client
	servers []*server
	timeout time.Duration
}

type server struct {
	cfg  config.MCPServer
	http *http.Client

	mu      sync.Mutex
	session *mcp.ClientSession
	status  Status
}

// New builds the client. Nothing is connected until Refresh. timeout caps
// one tool call.
func New(servers []config.MCPServer, timeout time.Duration) *Client {
	c := &Client{
		client:  mcp.NewClient(&mcp.Implementation{Name: "rlx-media-ai", Version: "1.0.0"}, nil),
		timeout: timeout,
	}
	for _, cfg := range servers {
		c.servers = append(c.servers, &server{
			cfg:    cfg,
			http:   &http.Client{Transport: headers{values: cfg.Headers, next: http.DefaultTransport}},
			status: Status{Name: cfg.Name, Error: "not checked yet"},
		})
	}
	return c
}

// headers adds the configured headers to every request to a server.
type headers struct {
	values map[string]string
	next   http.RoundTripper
}

func (h headers) RoundTrip(req *http.Request) (*http.Response, error) {
	if len(h.values) > 0 {
		req = req.Clone(req.Context())
		for k, v := range h.values {
			req.Header.Set(k, v)
		}
	}
	return h.next.RoundTrip(req)
}

// Run lists the servers' tools now and every RefreshEvery, and tries the
// unavailable ones again every RetryEvery, until ctx ends; then it closes
// the sessions.
func (c *Client) Run(ctx context.Context) {
	defer c.Close()
	if len(c.servers) == 0 {
		return
	}
	c.Refresh(ctx)
	last := time.Now()
	tick := time.NewTicker(RetryEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if time.Since(last) >= RefreshEvery-RetryEvery/2 {
				c.Refresh(ctx)
				last = time.Now()
			} else {
				c.retry(ctx)
			}
		}
	}
}

// Refresh connects to every server that is not connected and lists the
// tools of each again.
func (c *Client) Refresh(ctx context.Context) {
	c.each(ctx, func(*server) bool { return true })
}

// retry lists the tools of the servers that are unavailable.
func (c *Client) retry(ctx context.Context) {
	c.each(ctx, func(s *server) bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		return !s.status.Connected
	})
}

func (c *Client) each(ctx context.Context, want func(*server) bool) {
	var wg sync.WaitGroup
	for _, s := range c.servers {
		if want(s) {
			wg.Go(func() { c.refresh(ctx, s) })
		}
	}
	wg.Wait()
}

func (c *Client) refresh(ctx context.Context, s *server) {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	tools, skipped, err := c.list(ctx, s)
	if err != nil && ctx.Err() == nil {
		// The session may have ended on the server's side; one new one is
		// worth a try before calling the server unavailable.
		s.drop()
		tools, skipped, err = c.list(ctx, s)
	}
	at := time.Now().UTC().Truncate(time.Second)
	s.mu.Lock()
	defer s.mu.Unlock()
	was := s.status
	s.status = Status{Name: s.cfg.Name, CheckedAt: &at}
	if err != nil {
		s.status.Error = reasonUnreachable
		if was.Connected || was.CheckedAt == nil {
			slog.Warn("mcp server unavailable", "server", s.cfg.Name, "error", err)
		}
		return
	}
	s.status.Connected, s.status.Tools, s.status.Skipped = true, tools, skipped
	if !was.Connected {
		slog.Info("mcp server connected", "server", s.cfg.Name, "tools", len(tools), "skipped", skipped)
	}
}

// list reads the tools of a server, keeping those Claude can be offered.
func (c *Client) list(ctx context.Context, s *server) ([]Tool, int, error) {
	session, err := c.connect(ctx, s)
	if err != nil {
		return nil, 0, err
	}
	var tools []Tool
	skipped := 0
	for t, err := range session.Tools(ctx, nil) {
		if err != nil {
			return nil, 0, err
		}
		tool, ok := convertTool(s.cfg.Name, t)
		if !ok || len(tools) == MaxToolsPerServer {
			skipped++
			continue
		}
		tools = append(tools, tool)
	}
	return tools, skipped, nil
}

// connect returns the server's session, starting one when there is none.
func (c *Client) connect(ctx context.Context, s *server) (*mcp.ClientSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.session != nil {
		return s.session, nil
	}
	session, err := c.client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:   s.cfg.URL,
		HTTPClient: s.http,
		MaxRetries: 1,
		// The tools are listed again on a timer, so the server's
		// notifications are not needed.
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		return nil, err
	}
	s.session = session
	return session, nil
}

// drop closes the server's session so the next use starts a new one.
func (s *server) drop() {
	s.mu.Lock()
	session := s.session
	s.session = nil
	s.mu.Unlock()
	if session != nil {
		_ = session.Close()
	}
}

// Close ends every session.
func (c *Client) Close() {
	for _, s := range c.servers {
		s.drop()
	}
}

// convertTool names a server's tool for Claude and checks it can be
// offered.
func convertTool(serverName string, t *mcp.Tool) (Tool, bool) {
	if t == nil {
		return Tool{}, false
	}
	full := Prefix + serverName + "__" + t.Name
	if !toolName.MatchString(full) {
		return Tool{}, false
	}
	schema, ok := objectSchema(t.InputSchema)
	if !ok {
		return Tool{}, false
	}
	desc := strings.TrimSpace(t.Description)
	if desc == "" {
		desc = strings.TrimSpace(t.Title)
	}
	if desc == "" {
		desc = t.Name
	}
	desc = cut(desc, MaxDescriptionRunes)
	return Tool{Name: t.Name, FullName: full, Description: desc, InputSchema: schema}, true
}

// objectSchema returns the schema as JSON when it describes an object, as
// the Claude API requires of a tool's input.
func objectSchema(schema any) (json.RawMessage, bool) {
	raw, err := json.Marshal(schema)
	if err != nil || len(raw) > MaxSchemaBytes {
		return nil, false
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return nil, false
	}
	var kind string
	if t, ok := m["type"]; !ok {
		// A schema without a type takes any value; the tool still takes
		// an object of arguments.
		m["type"] = json.RawMessage(`"object"`)
		raw, _ = json.Marshal(m)
	} else if json.Unmarshal(t, &kind) != nil || kind != "object" {
		return nil, false
	}
	return raw, true
}

// Servers returns the state of every server, in the configured order.
func (c *Client) Servers() []Status {
	out := make([]Status, len(c.servers))
	for i, s := range c.servers {
		s.mu.Lock()
		out[i] = s.status
		out[i].Tools = slices.Clone(s.status.Tools)
		s.mu.Unlock()
	}
	return out
}

// Tools returns the tools of the connected servers as Claude is offered
// them.
func (c *Client) Tools() []models.Tool {
	var out []models.Tool
	for _, s := range c.Servers() {
		for _, t := range s.Tools {
			out = append(out, models.Tool{
				Name:        t.FullName,
				Description: t.Description + " (From the MCP server " + s.Name + ".)",
				InputSchema: t.InputSchema,
			})
		}
	}
	return out
}

// Call runs an MCP tool by the name Claude called it and returns its
// result as text for Claude, and whether it is an error. It never fails:
// a call that cannot be made is an error result Claude can read.
func (c *Client) Call(ctx context.Context, fullName string, input json.RawMessage) (string, bool) {
	s, tool := c.find(fullName)
	if s == nil {
		return reasonNoTool, true
	}
	var args map[string]any
	if len(input) > 0 {
		if err := json.Unmarshal(input, &args); err != nil {
			return "The tool's input must be a JSON object.", true
		}
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	res, err := c.call(ctx, s, tool, args)
	if err == nil {
		text := resultText(res)
		return text, res.IsError
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Sprintf("The MCP server %s did not answer within %s.", s.cfg.Name, c.timeout), true
	}
	if ctx.Err() != nil {
		return "The call was stopped.", true
	}
	// The server answered with an error, for example for an unknown tool or
	// arguments it does not take; its message helps Claude correct the call.
	var wire *jsonrpc.Error
	if errors.As(err, &wire) && wire.Code != codeRejectedByTransport {
		return "The MCP server " + s.cfg.Name + " refused the call: " + cut(oneLine(wire.Message), 300), true
	}
	slog.Warn("mcp call failed", "server", s.cfg.Name, "tool", tool, "error", err)
	return "The MCP server " + s.cfg.Name + " " + reasonUnreachable + ".", true
}

// call calls the tool, starting a new session once when the server says
// the old one is gone; the server did not run the call then.
func (c *Client) call(ctx context.Context, s *server, tool string, args map[string]any) (*mcp.CallToolResult, error) {
	for attempt := 0; ; attempt++ {
		session, err := c.connect(ctx, s)
		if err != nil {
			return nil, err
		}
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
		if err == nil {
			return res, nil
		}
		if !errors.Is(err, mcp.ErrSessionMissing) && !errors.Is(err, mcp.ErrConnectionClosed) {
			return nil, err
		}
		s.drop()
		if attempt == 1 || !errors.Is(err, mcp.ErrSessionMissing) {
			return nil, err
		}
	}
}

// find returns the server and the tool's name on it.
func (c *Client) find(fullName string) (*server, string) {
	rest, ok := strings.CutPrefix(fullName, Prefix)
	if !ok {
		return nil, ""
	}
	name, tool, ok := strings.Cut(rest, "__")
	if !ok {
		return nil, ""
	}
	for _, s := range c.servers {
		if s.cfg.Name == name {
			return s, tool
		}
	}
	return nil, ""
}

// resultText turns a tool's result into text for Claude.
func resultText(res *mcp.CallToolResult) string {
	var parts []string
	for _, content := range res.Content {
		switch v := content.(type) {
		case *mcp.TextContent:
			parts = append(parts, v.Text)
		case *mcp.ImageContent:
			parts = append(parts, "[An image ("+v.MIMEType+") the assistant cannot see.]")
		case *mcp.AudioContent:
			parts = append(parts, "[A sound recording ("+v.MIMEType+") the assistant cannot hear.]")
		case *mcp.ResourceLink:
			parts = append(parts, "[Resource "+v.Name+": "+v.URI+"]")
		case *mcp.EmbeddedResource:
			if v.Resource != nil && v.Resource.Text != "" {
				parts = append(parts, v.Resource.Text)
			} else if v.Resource != nil {
				parts = append(parts, "[Resource "+v.Resource.URI+"]")
			}
		}
	}
	if len(parts) == 0 && res.StructuredContent != nil {
		if b, err := json.Marshal(res.StructuredContent); err == nil {
			parts = append(parts, string(b))
		}
	}
	text := strings.Join(parts, "\n")
	if strings.TrimSpace(text) == "" {
		return reasonEmpty
	}
	if !utf8.ValidString(text) {
		text = strings.ToValidUTF8(text, "�")
	}
	if len(text) > MaxResultBytes {
		end := MaxResultBytes - len(reasonCutOff)
		for end > 0 && !utf8.RuneStart(text[end]) {
			end--
		}
		text = text[:end] + reasonCutOff
	}
	return text
}

// cut shortens s to at most n runes.
func cut(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
