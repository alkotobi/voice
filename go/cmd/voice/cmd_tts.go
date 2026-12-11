package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"voice/internal/tts"
)

// cmdSay handles `voice say ...`.
func cmdSay(args []string) {
	if has(args, "help") {
		usage()
		return
	}
	textFile := flag(args, "text-file")
	req := tts.Request{
		TextFile: textFile,
		Voice:    flag(args, "voice"),
		Rate:     atoiOr(flag(args, "rate"), 0),
		Out:      flag(args, "out"),
		Format:   flag(args, "format"),
		Play:     !has(args, "no-play"),
		Wait:     !has(args, "no-wait"),
	}
	if textFile == "" {
		req.Text = resolveText(args)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	res, err := tts.New().Speak(ctx, req)
	if err != nil {
		fail("%v", err)
	}
	emitResult(res)
}

// cmdVoices handles `voice voices ...`.
func cmdVoices(args []string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	voices, err := tts.New().Voices(ctx)
	if err != nil {
		fail("%v", err)
	}
	voices = tts.FilterVoices(voices, flag(args, "lang"))

	if has(args, "names") {
		for _, v := range voices {
			fmt.Printf("%s\t%s\n", v.Name, v.Locale)
		}
		return
	}
	printJSON(map[string]any{"status": "OK", "count": len(voices), "voices": voices})
}

// cmdPlay handles `voice play <file>`.
func cmdPlay(args []string) {
	rest := positional(args)
	needArgs(rest, 1, "an audio file path")
	path := rest[0]

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	if err := tts.New().Play(ctx, path, !has(args, "no-wait")); err != nil {
		fail("%v", err)
	}
	ok("file", path, "played", true)
}

// resolveText returns inline text, stdin when "-" is given, or stdin when no
// text is supplied and stdin is piped.
func resolveText(args []string) string {
	rest := positional(args)
	switch {
	case len(rest) == 1 && rest[0] == "-":
		if s, ok := readStdin(); ok {
			return s
		}
		die("no text on stdin (pipe text or pass it as arguments)")
	case len(rest) > 0:
		return strings.Join(rest, " ")
	default:
		if s, ok := readStdin(); ok {
			return s
		}
		die("no text to speak (pass text, --text-file, or pipe stdin)")
	}
	return ""
}

// readStdin reads stdin only when it is a pipe/file, never an interactive TTY.
func readStdin() (string, bool) {
	info, err := os.Stdin.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice != 0 {
		return "", false
	}
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", false
	}
	return string(b), true
}

// emitResult prints a tts.Result as {"status":"OK", ...fields}.
func emitResult(res *tts.Result) {
	b, err := json.Marshal(res)
	if err != nil {
		fail("encode: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		fail("encode: %v", err)
	}
	m["status"] = "OK"
	printJSON(m)
}
