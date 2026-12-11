package main

import (
	"fmt"
	"os"

	"voice/internal/mcpserver"
)

// cmdMCP runs the MCP server on stdio (stdout = JSON-RPC).
func cmdMCP() {
	if err := mcpserver.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "[voice-mcp] Fatal:", err)
		os.Exit(1)
	}
}
