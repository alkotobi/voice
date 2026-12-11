# voice

Text-to-speech for the local AI agent. One Go binary provides a CLI and an MCP
server over the **built-in macOS speech engine** (`say`) — offline, no API keys,
no downloads. Conversion uses `afconvert`/`ffmpeg`, playback uses `afplay`.

## What it can do

| Area | Capability |
|---|---|
| Speak | any text (inline, file, or stdin) → audio file, optionally played |
| Voices | list/filter the 180+ installed system voices by locale |
| Formats | `aiff` (native), `wav`, `m4a`, `caf` via afconvert, `mp3`, `flac`, `ogg` via ffmpeg |
| Control | voice name, words-per-minute rate, output path/format |
| Playback | `afplay`, blocking or background |
| AI use | MCP tools `tts_speak`, `tts_voices`, `tts_play` |

## Build

```bash
make build     # → bin/voice
make check     # gofmt + vet + tests + 800-line cap
```

Requirements: macOS (uses the system `say`/`afconvert`/`afplay`/`afinfo` tools),
Go 1.27+. `ffmpeg` is optional and only needed for mp3/flac/ogg.

## CLI

```bash
BIN=bin/voice

# Speak (synthesise + play) with the system default voice
$BIN say "Build finished. Three tests failed."

# Choose a voice and rate, save as m4a, don't play
$BIN say "Hello there." --voice Samantha --rate 190 --out hello.m4a --no-play

# Long prompt from a file; mp3 for sharing
$BIN say --text-file report.txt --format mp3 --out report.mp3 --no-play

# Pipe text from another command (use "-" or just pipe)
git log --oneline -5 | $BIN say - --voice Daniel --no-wait

# Find a voice
$BIN voices --lang en_US --names
$BIN voices --lang fr

# Play an existing file
$BIN play hello.m4a
```

All commands print JSON (diagnostics go to stderr). Example:

```json
{
  "status": "OK",
  "file": "/tmp/voice-123.aiff",
  "format": "aiff",
  "voice": "Samantha",
  "rate": 190,
  "bytes": 64364,
  "duration_sec": 1.36,
  "played": true,
  "temporary": true,
  "engine": "say"
}
```

Without `--out` the audio is written to a temporary file whose path is returned
(`"temporary": true`). Exit codes: `0` ok, `1` error, `2` usage.

## MCP server

```bash
$BIN mcp     # JSON-RPC on stdout, logs on stderr
```

| Tool | Purpose |
|---|---|
| `tts_speak` | text/text_file → audio file (voice, rate, out, format, play, wait); returns path, format, duration, bytes |
| `tts_voices` | list installed voices, optional `lang` filter (`en`, `en_US`, `fr`, …) |
| `tts_play` | play an existing audio file (`path`, `wait`) |

A typical agent flow: call `tts_speak` with `play=false` to get a file path to
hand to the user, or `play=true` to speak the answer aloud.

Register it in `~/.config/opencode/opencode.jsonc` as `voice` pointing at
`/Users/merhab/dev/ai_tools/voice/bin/voice mcp` (rebuild with `make build` after
changes).

## Safety notes

- Text is passed to `say` on **stdin** (`say -f -`), so quotes, dashes, newlines
  and unicode can never be interpreted as flags.
- The tool only deletes the intermediate AIFF it created for conversion; a path
  you pass as `out` is written exactly where you asked and returned.
- No network, no telemetry, no secrets. Everything runs locally.

## Layout

```
voice/
├── Makefile            build / check / mcp
├── AGENTS.md           agent-facing rules (read before editing)
├── bin/                voice binary (gitignored)
└── go/                 module voice (cmd + internal packages)
    ├── cmd/voice/      CLI dispatch
    └── internal/
        ├── tts/        say/voices/format/play engine
        └── mcpserver/  mcp-go tools
```
