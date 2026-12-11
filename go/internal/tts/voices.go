package tts

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

// Voice is one installed system voice.
type Voice struct {
	Name   string `json:"name"`
	Locale string `json:"locale"`
	Sample string `json:"sample,omitempty"`
}

var localeRE = regexp.MustCompile(`^[a-z]{2,3}([_-][A-Za-z0-9]+)+$`)

// Voices lists the voices installed on the machine via `say -v ?`.
func (e *Engine) Voices(ctx context.Context) ([]Voice, error) {
	if e.Say == "" {
		return nil, errNoSay
	}
	out, err := run(ctx, e.Say, []string{"-v", "?"}, nil)
	if err != nil {
		return nil, err
	}
	return ParseVoices(string(out)), nil
}

// ParseVoices parses the `say -v ?` table:
//
//	Samantha            en_US    # Hello! My name is Samantha.
//
// The name may contain spaces and parentheses, so the locale is the last field
// before the "#" sample marker.
func ParseVoices(text string) []Voice {
	var out []Voice
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		left, sample, _ := strings.Cut(line, "#")
		fields := strings.Fields(left)
		if len(fields) < 2 {
			continue
		}
		locale := fields[len(fields)-1]
		if !localeRE.MatchString(locale) {
			continue
		}
		out = append(out, Voice{
			Name:   strings.Join(fields[:len(fields)-1], " "),
			Locale: locale,
			Sample: strings.TrimSpace(sample),
		})
	}
	return out
}

// FilterVoices keeps voices matching a locale prefix such as "en" or "en_US"
// (case-insensitive, '-' and '_' treated the same). An empty filter returns all.
func FilterVoices(voices []Voice, lang string) []Voice {
	lang = normalizeLocale(lang)
	if lang == "" {
		return voices
	}
	var out []Voice
	for _, v := range voices {
		loc := normalizeLocale(v.Locale)
		if loc == lang || strings.HasPrefix(loc, lang+"_") {
			out = append(out, v)
		}
	}
	return out
}

func normalizeLocale(s string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "-", "_"))
}

var errNoSay = fmt.Errorf("macOS `say` not found (set VOICE_SAY to its path)")
