// Package tts wraps the macOS speech-synthesis tools (`say`, `afconvert`,
// `afplay`, `afinfo`, optional `ffmpeg`) behind one small API used by both the
// CLI and the MCP server.
package tts

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Request describes one text-to-speech job.
type Request struct {
	Text     string // inline text; ignored when TextFile is set and Text is blank
	TextFile string // path to a UTF-8 text file (for long prompts)
	Voice    string // system voice name; empty = system default
	Rate     int    // words per minute; 0 = system default
	Out      string // output path; empty = a temporary file
	Format   string // aiff|wav|m4a|mp3|caf|flac|ogg; empty = infer from Out
	Play     bool   // play the file after synthesis
	Wait     bool   // block until playback finishes
}

// Result is the JSON payload returned by Speak.
type Result struct {
	File        string  `json:"file"`
	Format      string  `json:"format"`
	Voice       string  `json:"voice,omitempty"`
	Rate        int     `json:"rate,omitempty"`
	Bytes       int64   `json:"bytes"`
	DurationSec float64 `json:"duration_sec,omitempty"`
	Played      bool    `json:"played"`
	PlayError   string  `json:"play_error,omitempty"`
	Temporary   bool    `json:"temporary,omitempty"`
	Engine      string  `json:"engine"`
}

// Speak synthesises req.Text (or req.TextFile) to an audio file and optionally
// plays it. The returned Result always describes the produced file.
func (e *Engine) Speak(ctx context.Context, req Request) (*Result, error) {
	if e.Say == "" {
		return nil, errNoSay
	}
	text, err := readInput(req)
	if err != nil {
		return nil, err
	}
	format, err := chooseFormat(req)
	if err != nil {
		return nil, err
	}

	target := req.Out
	temporary := false
	if target == "" {
		target, err = e.tempPath(e.OutDir, "voice-*", extForFormat(format))
		if err != nil {
			return nil, fmt.Errorf("create output path: %w", err)
		}
		temporary = true
	}

	synthPath := target
	intermediate := ""
	if format != FormatAIFF {
		intermediate, err = e.tempPath(filepath.Dir(target), ".voice-*", ".aiff")
		if err != nil {
			return nil, fmt.Errorf("create intermediate path: %w", err)
		}
		synthPath = intermediate
	}

	args := []string{"-f", "-", "-o", synthPath}
	if req.Voice != "" {
		args = append(args, "-v", req.Voice)
	}
	if req.Rate > 0 {
		args = append(args, "-r", strconv.Itoa(req.Rate))
	}
	if _, err := run(ctx, e.Say, args, strings.NewReader(text)); err != nil {
		removeQuiet(intermediate)
		return nil, err
	}
	if intermediate != "" {
		defer removeQuiet(intermediate)
		if err := e.convert(ctx, intermediate, target, format); err != nil {
			return nil, err
		}
	}

	res := &Result{
		File:        target,
		Format:      format,
		Voice:       req.Voice,
		Rate:        req.Rate,
		DurationSec: e.duration(ctx, target),
		Temporary:   temporary,
		Engine:      "say",
	}
	if info, statErr := os.Stat(target); statErr == nil {
		res.Bytes = info.Size()
	}
	if req.Play {
		if playErr := e.Play(ctx, target, req.Wait); playErr != nil {
			res.PlayError = playErr.Error()
		} else {
			res.Played = true
		}
	}
	return res, nil
}

// Play sends an audio file to the default output device. With wait=false the
// player is started in the background and reaped asynchronously.
func (e *Engine) Play(ctx context.Context, path string, wait bool) error {
	if e.Afplay == "" {
		return fmt.Errorf("afplay not found (set VOICE_AFPLAY)")
	}
	if _, err := os.Stat(path); err != nil {
		return err
	}
	if wait {
		_, err := run(ctx, e.Afplay, []string{path}, nil)
		return err
	}
	cmd := exec.Command(e.Afplay, path)
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// chooseFormat resolves the explicit format, else the Out extension, else AIFF.
func chooseFormat(req Request) (string, error) {
	if req.Format != "" {
		f, ok := NormalizeFormat(req.Format)
		if !ok {
			return "", fmt.Errorf("unsupported format %q (choose: %s)", req.Format, strings.Join(Formats, ", "))
		}
		return f, nil
	}
	if req.Out != "" {
		if f := FormatFromPath(req.Out); f != "" {
			return f, nil
		}
		return "", fmt.Errorf("cannot infer format from %q (pass format=...)", req.Out)
	}
	return FormatAIFF, nil
}

// readInput returns the text to speak, preferring inline text over a file.
func readInput(req Request) (string, error) {
	if strings.TrimSpace(req.Text) != "" {
		return req.Text, nil
	}
	if strings.TrimSpace(req.TextFile) != "" {
		b, err := os.ReadFile(req.TextFile)
		if err != nil {
			return "", fmt.Errorf("read text file: %w", err)
		}
		if strings.TrimSpace(string(b)) == "" {
			return "", fmt.Errorf("text file %q is empty", req.TextFile)
		}
		return string(b), nil
	}
	return "", fmt.Errorf("no text to speak (provide text or text_file)")
}

// tempPath creates a unique, non-existent path with the given prefix/suffix.
func (e *Engine) tempPath(dir, prefix, suffix string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, prefix+suffix)
	if err != nil {
		return "", err
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return name, nil
}

func removeQuiet(path string) {
	if path != "" {
		_ = os.Remove(path)
	}
}

var durationRE = regexp.MustCompile(`duration:\s*([0-9]+(?:\.[0-9]+)?)`)

// duration reads the estimated duration from afinfo; 0 when unavailable.
func (e *Engine) duration(ctx context.Context, path string) float64 {
	if e.Afinfo == "" {
		return 0
	}
	out, err := run(ctx, e.Afinfo, []string{path}, nil)
	if err != nil {
		return 0
	}
	return parseDuration(string(out))
}

func parseDuration(s string) float64 {
	m := durationRE.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	sec, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0
	}
	return sec
}
