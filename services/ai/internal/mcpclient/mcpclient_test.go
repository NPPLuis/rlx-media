package mcpclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/config"
)

// testServer is an MCP server over streamable HTTP with a few tools. Its
// handler can be replaced, as when the server restarts and forgets its
// sessions.
type testServer struct {
	*httptest.Server
	mu      sync.Mutex
	handler http.Handler
	auth    atomic.Value
	calls   atomic.Int32
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	ts := &testServer{}
	ts.restart()
	ts.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ts.auth.Store(r.Header.Get("Authorization"))
		ts.mu.Lock()
		h := ts.handler
		ts.mu.Unlock()
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(ts.Close)
	return ts
}

// restart puts a new handler in place, which knows none of the sessions.
func (ts *testServer) restart() {
	server := mcp.NewServer(&mcp.Implementation{Name: "docs", Version: "1"}, nil)
	object := json.RawMessage(`{"type":"object","properties":{"q":{"type":"string"}}}`)
	text := func(s string, isError bool) *mcp.CallToolResult {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}, IsError: isError}
	}
	server.AddTool(&mcp.Tool{Name: "search", Description: "Search the docs.", InputSchema: object}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ts.calls.Add(1)
		var args struct{ Q string }
		_ = json.Unmarshal(req.Params.Arguments, &args)
		return text("found "+args.Q, false), nil
	})
	server.AddTool(&mcp.Tool{Name: "broken", InputSchema: object}, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return text("the index is down", true), nil
	})
	server.AddTool(&mcp.Tool{Name: "slow", Description: "Takes its time.", InputSchema: object}, func(ctx context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})
	server.AddTool(&mcp.Tool{Name: strings.Repeat("x", 60), Description: "Too long a name once prefixed.", InputSchema: object}, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return text("never", false), nil
	})
	ts.mu.Lock()
	ts.handler = mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil)
	ts.mu.Unlock()
}

func TestClient(t *testing.T) {
	ts := newTestServer(t)
	down := httptest.NewServer(http.NotFoundHandler())
	down.Close()
	c := New([]config.MCPServer{
		{Name: "docs", URL: ts.URL, Headers: map[string]string{"Authorization": "Bearer docs-token"}},
		{Name: "gone", URL: down.URL},
	}, 300*time.Millisecond)
	defer c.Close()
	ctx := context.Background()

	before := c.Servers()
	if before[0].Connected || before[0].Error == "" || before[0].CheckedAt != nil {
		t.Fatalf("before the first refresh = %+v", before[0])
	}
	c.Refresh(ctx)

	servers := c.Servers()
	if len(servers) != 2 {
		t.Fatalf("servers = %+v", servers)
	}
	docs, gone := servers[0], servers[1]
	if !docs.Connected || docs.Skipped != 1 || len(docs.Tools) != 3 || docs.CheckedAt == nil {
		t.Fatalf("docs = %+v", docs)
	}
	if got := ts.auth.Load(); got != "Bearer docs-token" {
		t.Errorf("Authorization = %v", got)
	}
	if gone.Connected || gone.Error != reasonUnreachable || len(gone.Tools) != 0 {
		t.Fatalf("gone = %+v", gone)
	}

	tools := c.Tools()
	names := map[string]string{}
	for _, tool := range tools {
		names[tool.Name] = tool.Description
	}
	if len(tools) != 3 || names["mcp__docs__search"] != "Search the docs. (From the MCP server docs.)" || names["mcp__docs__broken"] != "broken (From the MCP server docs.)" {
		t.Fatalf("tools = %+v", names)
	}
	for _, tool := range tools {
		if !strings.Contains(string(tool.InputSchema), `"type":"object"`) {
			t.Errorf("schema of %s = %s", tool.Name, tool.InputSchema)
		}
	}

	tests := []struct {
		name    string
		tool    string
		input   string
		want    string
		isError bool
	}{
		{"result", "mcp__docs__search", `{"q":"frame rate"}`, "found frame rate", false},
		{"no input", "mcp__docs__search", ``, "found ", false},
		{"tool error", "mcp__docs__broken", `{}`, "the index is down", true},
		{"input not an object", "mcp__docs__search", `[1]`, "must be a JSON object", true},
		{"unknown tool on the server", "mcp__docs__nope", `{}`, "The MCP server docs refused the call", true},
		{"unknown server", "mcp__other__search", `{}`, reasonNoTool, true},
		{"not an MCP name", "get_timeline", `{}`, reasonNoTool, true},
		{"too slow", "mcp__docs__slow", `{}`, "did not answer within 300ms", true},
		{"unreachable", "mcp__gone__search", `{}`, "The MCP server gone could not be reached.", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, isError := c.Call(ctx, tt.tool, json.RawMessage(tt.input))
			if !strings.Contains(got, tt.want) || isError != tt.isError {
				t.Fatalf("Call = %q, %v; want %q, %v", got, isError, tt.want, tt.isError)
			}
		})
	}

	t.Run("a forgotten session is started again", func(t *testing.T) {
		ts.restart()
		calls := ts.calls.Load()
		got, isError := c.Call(ctx, "mcp__docs__search", json.RawMessage(`{"q":"again"}`))
		if got != "found again" || isError || ts.calls.Load() != calls+1 {
			t.Fatalf("Call = %q, %v, %d calls", got, isError, ts.calls.Load()-calls)
		}
	})

	t.Run("a stopped turn stops the call", func(t *testing.T) {
		stopped, cancel := context.WithCancel(ctx)
		cancel()
		if got, isError := c.Call(stopped, "mcp__docs__search", nil); !isError || got != "The call was stopped." {
			t.Fatalf("Call = %q, %v", got, isError)
		}
	})

	t.Run("a server that comes back is listed again", func(t *testing.T) {
		c.servers[1].cfg.URL = ts.URL
		c.retry(ctx)
		if s := c.Servers()[1]; !s.Connected || len(s.Tools) != 3 || s.Tools[1].FullName != "mcp__gone__search" {
			t.Fatalf("gone after refresh = %+v", s)
		}
	})
}

func TestNoServers(t *testing.T) {
	c := New(nil, time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c.Run(ctx)
	if len(c.Servers()) != 0 || len(c.Tools()) != 0 {
		t.Fatal("tools without servers")
	}
	if got, isError := c.Call(context.Background(), "mcp__docs__search", nil); !isError || got != reasonNoTool {
		t.Fatalf("Call = %q", got)
	}
}

func TestConvertTool(t *testing.T) {
	tests := []struct {
		name   string
		tool   *mcp.Tool
		ok     bool
		desc   string
		schema string
	}{
		{"plain", &mcp.Tool{Name: "search", Description: "  Search. ", InputSchema: map[string]any{"type": "object"}}, true, "Search.", `{"type":"object"}`},
		{"title instead of a description", &mcp.Tool{Name: "search", Title: "Search the docs", InputSchema: map[string]any{"type": "object"}}, true, "Search the docs", ""},
		{"schema without a type", &mcp.Tool{Name: "search", Description: "d", InputSchema: map[string]any{"properties": map[string]any{}}}, true, "d", `{"properties":{},"type":"object"}`},
		{"schema of a string", &mcp.Tool{Name: "search", InputSchema: map[string]any{"type": "string"}}, false, "", ""},
		{"no schema", &mcp.Tool{Name: "search"}, false, "", ""},
		{"name with a dot", &mcp.Tool{Name: "docs.search", InputSchema: map[string]any{"type": "object"}}, false, "", ""},
		{"long description", &mcp.Tool{Name: "search", Description: strings.Repeat("é", MaxDescriptionRunes+5), InputSchema: map[string]any{"type": "object"}}, true, strings.Repeat("é", MaxDescriptionRunes-1) + "…", ""},
		{"huge schema", &mcp.Tool{Name: "search", InputSchema: map[string]any{"type": "object", "description": strings.Repeat("a", MaxSchemaBytes)}}, false, "", ""},
		{"nil", nil, false, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := convertTool("docs", tt.tool)
			if ok != tt.ok {
				t.Fatalf("ok = %v, want %v (%+v)", ok, tt.ok, got)
			}
			if !ok {
				return
			}
			if got.FullName != "mcp__docs__"+tt.tool.Name || got.Description != tt.desc {
				t.Errorf("tool = %+v", got)
			}
			if tt.schema != "" && string(got.InputSchema) != tt.schema {
				t.Errorf("schema = %s, want %s", got.InputSchema, tt.schema)
			}
		})
	}
}

func TestResultText(t *testing.T) {
	long := strings.Repeat("é", MaxResultBytes)
	tests := []struct {
		name string
		res  *mcp.CallToolResult
		want string
	}{
		{"texts joined", &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "a"}, &mcp.TextContent{Text: "b"}}}, "a\nb"},
		{"image described", &mcp.CallToolResult{Content: []mcp.Content{&mcp.ImageContent{MIMEType: "image/png", Data: []byte{1}}}}, "[An image (image/png) the assistant cannot see.]"},
		{"link", &mcp.CallToolResult{Content: []mcp.Content{&mcp.ResourceLink{Name: "Guide", URI: "https://docs.example/guide"}}}, "[Resource Guide: https://docs.example/guide]"},
		{"embedded text", &mcp.CallToolResult{Content: []mcp.Content{&mcp.EmbeddedResource{Resource: &mcp.ResourceContents{URI: "file:///a", Text: "inside"}}}}, "inside"},
		{"structured only", &mcp.CallToolResult{Content: []mcp.Content{}, StructuredContent: map[string]any{"fps": 24}}, `{"fps":24}`},
		{"nothing", &mcp.CallToolResult{}, reasonEmpty},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resultText(tt.res); got != tt.want {
				t.Fatalf("resultText = %q, want %q", got, tt.want)
			}
		})
	}
	t.Run("cut at the limit on a character boundary", func(t *testing.T) {
		got := resultText(&mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: long}}})
		if len(got) > MaxResultBytes || !strings.HasSuffix(got, reasonCutOff) || !strings.HasPrefix(got, "éé") {
			t.Fatalf("cut result: %d bytes, ends %q", len(got), got[len(got)-50:])
		}
		if body := strings.TrimSuffix(got, reasonCutOff); strings.ContainsRune(body, '�') {
			t.Fatal("a character was split")
		}
	})
}
