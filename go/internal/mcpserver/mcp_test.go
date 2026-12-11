package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestArgHelpers(t *testing.T) {
	args := map[string]any{
		"text":   "hi",
		"n":      float64(180),
		"numstr": "7",
		"flag":   true,
	}
	if got := strArg(args, "text"); got != "hi" {
		t.Errorf("strArg = %q", got)
	}
	if got := strArg(args, "missing"); got != "" {
		t.Errorf("strArg missing = %q", got)
	}
	if intArg(args, "n") != 180 || intArg(args, "numstr") != 7 || intArg(args, "nope") != 0 {
		t.Errorf("intArg failed: %d %d %d", intArg(args, "n"), intArg(args, "numstr"), intArg(args, "nope"))
	}
	if !boolArg(args, "flag") || boolArg(args, "missing") {
		t.Error("boolArg failed")
	}
	if !boolArgDefault(args, "missing", true) {
		t.Error("boolArgDefault absent should use default")
	}
	if boolArgDefault(map[string]any{"x": false}, "x", true) {
		t.Error("boolArgDefault present should use value")
	}
}

func TestJSONHandlerShapes(t *testing.T) {
	okHandler := jsonHandler(func(_ context.Context, _ map[string]any) (any, error) {
		return map[string]any{"hello": "world"}, nil
	})
	res, err := okHandler(context.Background(), mcp.CallToolRequest{})
	if err != nil {
		t.Fatalf("unexpected protocol error: %v", err)
	}
	if res.IsError {
		t.Fatal("success result flagged as error")
	}
	text := extractText(t, res)
	var payload map[string]any
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		t.Fatalf("payload not JSON: %v (%s)", err, text)
	}
	if payload["hello"] != "world" {
		t.Errorf("payload = %v", payload)
	}

	errHandler := jsonHandler(func(_ context.Context, _ map[string]any) (any, error) {
		return nil, errors.New("boom")
	})
	res, err = errHandler(context.Background(), mcp.CallToolRequest{})
	if err != nil {
		t.Fatalf("business error must not escape as protocol error: %v", err)
	}
	if !res.IsError {
		t.Fatal("business error must set isError")
	}
	if got := extractText(t, res); !strings.Contains(got, "boom") {
		t.Errorf("error text = %q", got)
	}
}

func TestCompactIsSingleLine(t *testing.T) {
	out := compact(map[string]any{"b": 1, "a": "x<y&z"})
	if strings.Contains(out, "\n") {
		t.Errorf("compact output has newlines: %q", out)
	}
	if strings.Contains(out, "&lt;") || strings.Contains(out, "&amp;") {
		t.Errorf("html escaping present: %q", out)
	}
}

func extractText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if len(res.Content) == 0 {
		t.Fatal("empty result content")
	}
	tc, ok := res.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("content type %T, want TextContent", res.Content[0])
	}
	return tc.Text
}
