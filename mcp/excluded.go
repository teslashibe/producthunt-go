package mcp

// Excluded enumerates exported methods on *producthunt.Client that are
// intentionally not exposed via MCP. Each entry must have a non-empty reason.
//
// The coverage test in mcp_test.go fails if any exported method on *Client is
// neither wrapped by a Tool nor present in this map (or vice-versa: if an
// entry here doesn't correspond to a real method).
//
// When the underlying client gains a new method:
//   - prefer to add an MCP tool for it (see posts.go / users.go / etc.)
//   - if the method is unsuitable for an agent (internal observability,
//     auth-only helper, etc.), add it here with a reason
var Excluded = map[string]string{
	"Token":     "internal auth helper; surfacing the bearer token to an agent would leak credentials",
	"RateLimit": "internal observability; surfaced via the host application's MCP middleware, not as a callable tool",
	"GetMe":     "host liveness probe: an alias of GetViewer for the host's credential prober; agents call producthunt_get_viewer",
}
