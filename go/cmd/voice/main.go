// voice — CLI + MCP server for macOS text-to-speech.
//
// Dispatch style follows office-tool / whatsapp-agent-tool: hand-rolled flags,
// JSON status shapes, diagnostics on stderr, exit 1 on failure / 2 on usage.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const version = "0.1.0"

// valueFlags are flags that consume the next argument (or use --name=value).
var valueFlags = map[string]bool{
	"voice": true, "rate": true, "out": true, "format": true,
	"text-file": true, "lang": true,
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	switch args[0] {
	case "say", "speak":
		cmdSay(args[1:])
	case "voices", "list":
		cmdVoices(args[1:])
	case "play":
		cmdPlay(args[1:])
	case "mcp":
		cmdMCP()
	case "version", "--version", "-v":
		fmt.Println(version)
	case "help", "--help", "-h":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "voice: unknown command %q\n\n", args[0])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `voice — macOS text-to-speech (CLI and MCP server)

usage:
  voice say <text...>        [--voice NAME] [--rate WPM] [--out FILE]
                             [--format aiff|wav|m4a|mp3|caf|flac|ogg]
                             [--no-play] [--no-wait]
  voice say --text-file F    speak the contents of a UTF-8 file
  voice say -                read text from stdin
  voice voices [--lang en_US|en|fr] [--names]
  voice play <file>          [--no-wait]
  voice mcp                  run the MCP server on stdio (stdout = JSON-RPC)

notes:
  Synthesis uses macOS say; wav/m4a/caf convert via afconvert, mp3/flac/ogg
  via ffmpeg (optional). Playback uses afplay. Without --out the audio goes to
  a temporary file whose path is returned. All commands print JSON; exit codes
  are 0 ok, 1 error, 2 usage.
`)
}

// --- flag helpers (office-tool / whatsapp-agent-tool style) ---

// flag returns the value of --name value or --name=value.
func flag(args []string, name string) string {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--"+name {
			if i+1 < len(args) {
				return args[i+1]
			}
			return ""
		}
		if strings.HasPrefix(a, "--"+name+"=") {
			return strings.TrimPrefix(a, "--"+name+"=")
		}
	}
	return ""
}

// has reports whether the bare boolean flag is present.
func has(args []string, name string) bool {
	for _, a := range args {
		if a == "--"+name {
			return true
		}
	}
	return false
}

// positional returns args with flags and their values removed.
func positional(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "--") {
			name := strings.TrimPrefix(a, "--")
			if strings.Contains(name, "=") {
				continue
			}
			if valueFlags[name] {
				i++
			}
			continue
		}
		out = append(out, a)
	}
	return out
}

// --- output helpers ---

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

// ok prints {"status":"OK", ...pairs} and exits 0.
func ok(pairs ...any) {
	m := map[string]any{"status": "OK"}
	for i := 0; i+1 < len(pairs); i += 2 {
		m[fmt.Sprint(pairs[i])] = pairs[i+1]
	}
	printJSON(m)
}

// fail prints {"status":"ERROR","error":...} on stdout and exits 1.
func fail(format string, a ...any) {
	printJSON(map[string]any{"status": "ERROR", "error": fmt.Sprintf(format, a...)})
	os.Exit(1)
}

// die prints to stderr (for usage-level errors) and exits 2.
func die(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "voice: "+format+"\n", a...)
	os.Exit(2)
}

func needArgs(args []string, n int, what string) {
	if len(args) < n {
		die("%s required (see `voice help`)", what)
	}
}

func atoiOr(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
