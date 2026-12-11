package mcpserver

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"

	"voice/internal/tts"
)

// registerTools adds the text-to-speech tools.
func (s *Server) registerTools() {
	s.srv.AddTool(mcp.NewTool("tts_speak",
		mcp.WithToolTitle("Text to speech (macOS say)"),
		mcp.WithDescription("Synthesise text to an audio file with the built-in macOS `say` engine and optionally play it. Returns the output file path, format, duration and size. Use voice from tts_voices; omit voice for the system default. Formats: aiff (native), wav/m4a/caf via afconvert, mp3/flac/ogg via ffmpeg. Without `out` the audio is written to a temporary file whose path is returned."),
		mcp.WithString("text", mcp.Description("Text to speak")),
		mcp.WithString("text_file", mcp.Description("Path to a UTF-8 text file to speak (alternative to text; use for long prompts)")),
		mcp.WithString("voice", mcp.Description("Voice name from tts_voices (e.g. Samantha); omit for the system default")),
		mcp.WithNumber("rate", mcp.Description("Speech rate in words per minute (e.g. 180); omit for the system default")),
		mcp.WithString("out", mcp.Description("Absolute output path (extension sets the format unless format is given)")),
		mcp.WithString("format", mcp.Enum("aiff", "wav", "m4a", "mp3", "caf", "flac", "ogg"), mcp.Description("Output audio format; default aiff (or inferred from out)")),
		mcp.WithBoolean("play", mcp.Description("Play the audio after synthesis (default true)")),
		mcp.WithBoolean("wait", mcp.Description("Block until playback finishes (default true; false starts afplay in the background)")),
	), jsonHandler(func(ctx context.Context, args map[string]any) (any, error) {
		text := strArg(args, "text")
		textFile := strArg(args, "text_file")
		if strings.TrimSpace(text) == "" && strings.TrimSpace(textFile) == "" {
			return nil, fmt.Errorf("provide text or text_file")
		}
		ctx2, cancel := withTimeout(ctx)
		defer cancel()
		res, err := tts.New().Speak(ctx2, tts.Request{
			Text:     text,
			TextFile: textFile,
			Voice:    strArg(args, "voice"),
			Rate:     intArg(args, "rate"),
			Out:      strArg(args, "out"),
			Format:   strArg(args, "format"),
			Play:     boolArgDefault(args, "play", true),
			Wait:     boolArgDefault(args, "wait", true),
		})
		if err != nil {
			return nil, err
		}
		return res, nil
	}))

	s.srv.AddTool(mcp.NewTool("tts_voices",
		mcp.WithToolTitle("List installed speech voices"),
		mcp.WithDescription("List the macOS speech voices installed on this machine (name, locale, sample). Optionally filter by locale prefix such as en, en_US or fr."),
		mcp.WithString("lang", mcp.Description("Locale filter: en, en_US, fr, ar, ... (case-insensitive)")),
	), jsonHandler(func(ctx context.Context, args map[string]any) (any, error) {
		ctx2, cancel := withTimeout(ctx)
		defer cancel()
		voices, err := tts.New().Voices(ctx2)
		if err != nil {
			return nil, err
		}
		lang := strArg(args, "lang")
		voices = tts.FilterVoices(voices, lang)
		return map[string]any{
			"status": "OK",
			"count":  len(voices),
			"lang":   lang,
			"voices": voices,
		}, nil
	}))

	s.srv.AddTool(mcp.NewTool("tts_play",
		mcp.WithToolTitle("Play an audio file"),
		mcp.WithDescription("Play an existing audio file through the default macOS output device with afplay. Set wait=false to start it in the background."),
		mcp.WithString("path", mcp.Required(), mcp.Description("Absolute path to the audio file")),
		mcp.WithBoolean("wait", mcp.Description("Block until playback finishes (default true)")),
	), jsonHandler(func(ctx context.Context, args map[string]any) (any, error) {
		path := strArg(args, "path")
		if strings.TrimSpace(path) == "" {
			return nil, fmt.Errorf("path is required")
		}
		ctx2, cancel := withTimeout(ctx)
		defer cancel()
		if err := tts.New().Play(ctx2, path, boolArgDefault(args, "wait", true)); err != nil {
			return nil, err
		}
		return map[string]any{"status": "OK", "file": path, "played": true}, nil
	}))
}
