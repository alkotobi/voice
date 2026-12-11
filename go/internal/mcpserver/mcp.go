// Package mcpserver exposes voice TTS over the Model Context Protocol,
// following the same mcp-go pattern as office-tool / whatsapp-agent-tool.
// stdout is JSON-RPC only; every diagnostic goes to stderr.
package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const defaultTimeout = 10 * time.Minute

// Server wraps an mcp-go server with the TTS tools registered.
type Server struct {
	srv *server.MCPServer
}

// New builds the server with every tool registered.
func New() *Server {
	s := &Server{}
	s.srv = server.NewMCPServer("voice", "0.1.0")
	s.registerTools()
	return s
}

// Serve runs the stdio transport (MCP protocol on stdout).
func (s *Server) Serve() error {
	return server.ServeStdio(s.srv)
}

// Start logs a banner on stderr, then serves. Fatal errors return to caller.
func Start() error {
	fmt.Fprintln(os.Stderr, "[voice-mcp] Server started (engine=say+afconvert+afplay+afinfo)")
	return New().Serve()
}

// --- result helpers (office-tool conventions) ---

func replyErr(err error) *mcp.CallToolResult {
	return mcp.NewToolResultError("Error: " + err.Error())
}

// compact emits single-line JSON without HTML escaping (JSON.stringify parity).
func compact(v any) string {
	buf, err := json.Marshal(v)
	if err != nil {
		return `{"error":"marshal failed"}`
	}
	return string(buf)
}

// toolResultJSON is the common data reply.
func toolResultJSON(v any) *mcp.CallToolResult {
	return mcp.NewToolResultText(compact(v))
}

// --- argument helpers ---

func strArg(args map[string]any, key string) string {
	if v, ok := args[key]; ok && v != nil {
		switch t := v.(type) {
		case string:
			return t
		default:
			return fmt.Sprint(t)
		}
	}
	return ""
}

func boolArg(args map[string]any, key string) bool {
	if v, ok := args[key]; ok {
		switch t := v.(type) {
		case bool:
			return t
		case string:
			return t == "true" || t == "yes" || t == "1"
		}
	}
	return false
}

// boolArgDefault reads a bool with a default when the key is absent.
func boolArgDefault(args map[string]any, key string, def bool) bool {
	if _, ok := args[key]; !ok {
		return def
	}
	return boolArg(args, key)
}

func intArg(args map[string]any, key string) int {
	if v, ok := args[key]; ok {
		switch t := v.(type) {
		case float64:
			return int(t)
		case int:
			return t
		case string:
			var n int
			fmt.Sscanf(t, "%d", &n)
			return n
		}
	}
	return 0
}

// withTimeout gives a context a deadline if the client did not set one.
func withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, defaultTimeout)
}

// handlerFn is a data function: takes the request context and raw arguments,
// returns a JSON-serialisable payload or an error.
type handlerFn func(ctx context.Context, args map[string]any) (any, error)

// jsonHandler adapts handlerFn into an mcp handler: business errors become
// tool errors (isError), the Go error return stays reserved for protocol bugs.
func jsonHandler(fn handlerFn) func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		v, err := fn(ctx, req.GetArguments())
		if err != nil {
			return replyErr(err), nil
		}
		return toolResultJSON(v), nil
	}
}
