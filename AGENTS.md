# AGENTS.md — voice (read before editing this folder)

macOS text-to-speech as a CLI **and** an MCP server for local AI agents. One Go
binary (`bin/voice`) wraps the system tools; module `voice` lives in `go/`, and
the Makefile at the folder root builds/checks it.

## Hard rules

1. **macOS-only by design.** Synthesis is `/usr/bin/say`; `afconvert`/`afplay`/
   `afinfo` handle conversion, playback and duration; `ffmpeg` (optional) adds
   mp3/flac/ogg. Do not port to Linux or shell out to Python — that is a
   different project. Missing tools must produce a clear error naming the
   `VOICE_*` override.
2. **stdout is payload, stderr is diagnostics.** For `voice mcp` this is
   non-negotiable: JSON-RPC owns stdout. Banners, progress and warnings go to
   stderr only.
3. **Never touch user files you did not create.** `--out`/`out` is written by
   the caller's choice and is overwritten (say/afconvert convention); the path is
   always returned so callers can verify. Only delete the intermediate AIFF this
   tool creates for conversion.
4. **Text goes through stdin, never argv.** `say` is invoked as `say -f -` with
   the text on stdin, so unicode/newlines/quotes/dashes can never be parsed as
   flags or mangled by the shell.
5. **Files stay under 800 lines** (`make check-lines` enforces it). Split into a
   new file/package before exceeding.
6. **Tests are deterministic.** No network, no clock, no randomness. Pure
   parsers (voices table, duration, formats) are unit-tested; real synthesis
   tests `t.Skip` when `say`/`afconvert` are unavailable and write only to
   `t.TempDir()`.
7. **No audio is played by tests.** `Play` stays false in unit tests so CI never
   makes noise; playback is exercised only manually.

## Verification

```bash
make check     # gofmt + go vet + go test ./... + 800-line cap
make build     # → bin/voice
make mcp       # run the MCP server on stdio
```

## Layout

- `go/cmd/voice/` — CLI dispatch (`main.go`, `cmd_tts.go`, `cmd_mcp.go`)
- `go/internal/tts/` — engine: `tts.go` (Speak/Play), `voices.go` (list/filter),
  `format.go` (format inference + conversion), `exec.go` (tool lookup + runner)
- `go/internal/mcpserver/` — mcp-go tools (`mcp.go`, `tools.go`)
- `bin/` — built binary (gitignored)

## Env overrides

`VOICE_SAY`, `VOICE_AFCONVERT`, `VOICE_AFPLAY`, `VOICE_AFINFO`, `VOICE_FFMPEG`,
`VOICE_OUT_DIR` — for unusual installs and tests. Defaults are PATH lookups and
`os.TempDir()`.

## MCP registration

`~/.config/opencode/opencode.jsonc` → a `voice` entry runs
`/Users/merhab/dev/ai_tools/voice/bin/voice mcp`. Rebuild with `make build` after
code changes (the entry uses the absolute binary path).
