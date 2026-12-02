package handlers

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/mcpclient"
)

// mcpServerView is an MCP server as the API lists it. Its address and
// headers stay private: they can hold the server's token.
type mcpServerView struct {
	Name      string           `json:"name"`
	Status    string           `json:"status"`
	Error     *string          `json:"error"`
	Tools     []mcpclient.Tool `json:"tools"`
	Skipped   int              `json:"skipped_tools"`
	CheckedAt *time.Time       `json:"checked_at"`
}

func newMCPServerView(s mcpclient.Status) mcpServerView {
	v := mcpServerView{Name: s.Name, Status: "connected", Tools: s.Tools, Skipped: s.Skipped, CheckedAt: s.CheckedAt}
	if !s.Connected {
		v.Status = "unavailable"
		reason := s.Error
		v.Error = &reason
	}
	if v.Tools == nil {
		v.Tools = []mcpclient.Tool{}
	}
	return v
}

// listMCPServers lists the configured MCP servers with their tools, in the
// configured order.
func (h *Handler) listMCPServers(c *gin.Context) {
	page, ok := pageQuery(c)
	if !ok {
		return
	}
	all := h.assistant.MCPServers()
	from := min((page.Page-1)*page.PerPage, len(all))
	to := min(from+page.PerPage, len(all))
	out := make([]mcpServerView, 0, to-from)
	for _, s := range all[from:to] {
		out = append(out, newMCPServerView(s))
	}
	listResponse(c, out, page, int64(len(all)))
}
