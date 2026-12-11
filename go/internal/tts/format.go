package tts

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

// Audio formats this tool can write. aiff is produced by `say` directly; the
// rest go through afconvert (wav, m4a, caf) or ffmpeg (mp3, flac, ogg).
const (
	FormatAIFF = "aiff"
	FormatWAV  = "wav"
	FormatM4A  = "m4a"
	FormatCAF  = "caf"
	FormatMP3  = "mp3"
	FormatFLAC = "flac"
	FormatOGG  = "ogg"
)

// Formats is the canonical list, in display order.
var Formats = []string{FormatAIFF, FormatWAV, FormatM4A, FormatMP3, FormatCAF, FormatFLAC, FormatOGG}

// extToFormat maps every accepted file extension to its canonical format.
var extToFormat = map[string]string{
	".aiff": FormatAIFF, ".aif": FormatAIFF, ".aifc": FormatAIFF,
	".wav": FormatWAV, ".wave": FormatWAV,
	".m4a": FormatM4A, ".m4af": FormatM4A,
	".caf":  FormatCAF,
	".mp3":  FormatMP3,
	".flac": FormatFLAC,
	".ogg":  FormatOGG, ".opus": FormatOGG,
}

// NormalizeFormat accepts "mp3", ".mp3", "AIF", "wave", "m4af" and returns the
// canonical name plus whether it is supported.
func NormalizeFormat(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimPrefix(s, ".")
	switch s {
	case "aif", "aifc":
		return FormatAIFF, true
	case "wave":
		return FormatWAV, true
	case "m4af":
		return FormatM4A, true
	}
	for _, f := range Formats {
		if s == f {
			return f, true
		}
	}
	return "", false
}

// FormatFromPath infers a format from a file extension, or "" if unknown.
func FormatFromPath(path string) string {
	return extToFormat[strings.ToLower(filepath.Ext(path))]
}

func extForFormat(format string) string {
	if format == FormatAIFF {
		return ".aiff"
	}
	return "." + format
}

// convert turns a source AIFF into dst in the requested format.
func (e *Engine) convert(ctx context.Context, src, dst, format string) error {
	switch format {
	case FormatAIFF:
		return nil // say writes AIFF natively
	case FormatWAV:
		if e.Afconvert == "" {
			return fmt.Errorf("afconvert not found (needed for %s; set VOICE_AFCONVERT)", format)
		}
		_, err := run(ctx, e.Afconvert, []string{"-f", "WAVE", "-d", "LEI16@22050", src, dst}, nil)
		return err
	case FormatM4A:
		if e.Afconvert == "" {
			return fmt.Errorf("afconvert not found (needed for %s; set VOICE_AFCONVERT)", format)
		}
		_, err := run(ctx, e.Afconvert, []string{"-f", "m4af", "-d", "aac", src, dst}, nil)
		return err
	case FormatCAF:
		if e.Afconvert == "" {
			return fmt.Errorf("afconvert not found (needed for %s; set VOICE_AFCONVERT)", format)
		}
		_, err := run(ctx, e.Afconvert, []string{"-f", "caff", "-d", "LEI16@22050", src, dst}, nil)
		return err
	case FormatMP3:
		return e.ffmpegConvert(ctx, src, dst, "libmp3lame", "-qscale:a", "2")
	case FormatFLAC:
		return e.ffmpegConvert(ctx, src, dst, "flac")
	case FormatOGG:
		return e.ffmpegConvert(ctx, src, dst, "libvorbis", "-qscale:a", "5")
	default:
		return fmt.Errorf("unsupported format %q", format)
	}
}

// ffmpegConvert uses ffmpeg for formats the macOS tools cannot write.
func (e *Engine) ffmpegConvert(ctx context.Context, src, dst, codec string, extra ...string) error {
	if e.FFmpeg == "" {
		return fmt.Errorf("ffmpeg not found (needed for %s; set VOICE_FFMPEG)", filepath.Ext(dst))
	}
	args := []string{"-y", "-loglevel", "error", "-i", src, "-codec:a", codec}
	args = append(args, extra...)
	args = append(args, dst)
	_, err := run(ctx, e.FFmpeg, args, nil)
	return err
}
