package tts

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Engine runs the macOS speech-synthesis and audio tools. Zero values are not
// usable; construct one with New.
type Engine struct {
	Say       string // /usr/bin/say   (VOICE_SAY)
	Afconvert string // /usr/bin/afconvert (VOICE_AFCONVERT)
	Afplay    string // /usr/bin/afplay (VOICE_AFPLAY)
	Afinfo    string // /usr/bin/afinfo (VOICE_AFINFO)
	FFmpeg    string // optional, for mp3/flac/ogg (VOICE_FFMPEG)
	OutDir    string // where temp input/output files go (VOICE_OUT_DIR)
}

// New resolves the tool paths once. Missing optional tools stay empty and only
// matter when a format/playback needs them.
func New() *Engine {
	out := os.Getenv("VOICE_OUT_DIR")
	if out == "" {
		out = os.TempDir()
	}
	return &Engine{
		Say:       resolve("VOICE_SAY", "say"),
		Afconvert: resolve("VOICE_AFCONVERT", "afconvert"),
		Afplay:    resolve("VOICE_AFPLAY", "afplay"),
		Afinfo:    resolve("VOICE_AFINFO", "afinfo"),
		FFmpeg:    resolve("VOICE_FFMPEG", "ffmpeg"),
		OutDir:    out,
	}
}

// resolve honours an env override (a path or a name) and otherwise looks the
// tool up on PATH. An empty result means the tool is unavailable.
func resolve(envName, name string) string {
	if v := strings.TrimSpace(os.Getenv(envName)); v != "" {
		return v
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	return ""
}

// run executes a tool with optional stdin and returns stdout. stderr is folded
// into the error so callers get an actionable message instead of a bare exit
// status.
func run(ctx context.Context, name string, args []string, stdin io.Reader) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if stdin != nil {
		cmd.Stdin = stdin
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		base := filepath.Base(name)
		if msg != "" {
			return stdout.Bytes(), fmt.Errorf("%s: %w: %s", base, err, msg)
		}
		return stdout.Bytes(), fmt.Errorf("%s: %w", base, err)
	}
	return stdout.Bytes(), nil
}
