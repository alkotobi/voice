package tts

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestParseVoices(t *testing.T) {
	raw := "Samantha            en_US    # Hello! My name is Samantha.\n" +
		"Eddy (French (Canada)) fr_CA    # Bonjour! Je m’appelle Eddy.\n" +
		"Amira               ms_MY    # Helo! Nama saya Amira.\n" +
		"\n" +
		"garbage line without locale\n"
	got := ParseVoices(raw)
	if len(got) != 3 {
		t.Fatalf("got %d voices, want 3: %+v", len(got), got)
	}
	if got[0].Name != "Samantha" || got[0].Locale != "en_US" {
		t.Errorf("voice[0] = %+v", got[0])
	}
	if got[1].Name != "Eddy (French (Canada))" || got[1].Locale != "fr_CA" {
		t.Errorf("voice[1] = %+v", got[1])
	}
	if got[2].Sample != "Helo! Nama saya Amira." {
		t.Errorf("voice[2] sample = %q", got[2].Sample)
	}
}

func TestFilterVoices(t *testing.T) {
	vs := []Voice{
		{Name: "A", Locale: "en_US"},
		{Name: "B", Locale: "en_GB"},
		{Name: "C", Locale: "fr_FR"},
		{Name: "D", Locale: "en-scotland"},
	}
	if got := FilterVoices(vs, ""); len(got) != 4 {
		t.Errorf("empty filter = %d", len(got))
	}
	if got := FilterVoices(vs, "en"); len(got) != 3 {
		t.Errorf("en filter = %d: %+v", len(got), got)
	}
	if got := FilterVoices(vs, "en-us"); len(got) != 1 || got[0].Name != "A" {
		t.Errorf("en-us filter = %+v", got)
	}
	if got := FilterVoices(vs, "fr"); len(got) != 1 || got[0].Name != "C" {
		t.Errorf("fr filter = %+v", got)
	}
}

func TestFormats(t *testing.T) {
	cases := map[string]string{
		"mp3": FormatMP3, ".MP3": FormatMP3, "aif": FormatAIFF, "wave": FormatWAV,
		"m4af": FormatM4A, "ogg": FormatOGG,
	}
	for in, want := range cases {
		got, ok := NormalizeFormat(in)
		if !ok || got != want {
			t.Errorf("NormalizeFormat(%q) = %q,%v want %q", in, got, ok, want)
		}
	}
	if _, ok := NormalizeFormat("midi"); ok {
		t.Error("midi should be unsupported")
	}
	if FormatFromPath("/tmp/a.WAV") != FormatWAV {
		t.Error("FormatFromPath wav")
	}
	if FormatFromPath("/tmp/a.xyz") != "" {
		t.Error("FormatFromPath unknown")
	}
}

func TestChooseFormat(t *testing.T) {
	if f, err := chooseFormat(Request{}); err != nil || f != FormatAIFF {
		t.Errorf("default = %q,%v", f, err)
	}
	if f, err := chooseFormat(Request{Out: "/tmp/x.mp3"}); err != nil || f != FormatMP3 {
		t.Errorf("infer = %q,%v", f, err)
	}
	if f, err := chooseFormat(Request{Format: "wav"}); err != nil || f != FormatWAV {
		t.Errorf("explicit = %q,%v", f, err)
	}
	if _, err := chooseFormat(Request{Out: "/tmp/x.xyz"}); err == nil {
		t.Error("expected error for unknown extension")
	}
	if _, err := chooseFormat(Request{Format: "midi"}); err == nil {
		t.Error("expected error for unsupported format")
	}
}

func TestReadInput(t *testing.T) {
	if s, err := readInput(Request{Text: "hi"}); err != nil || s != "hi" {
		t.Errorf("inline = %q,%v", s, err)
	}
	if _, err := readInput(Request{}); err == nil {
		t.Error("expected error for empty input")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "in.txt")
	if err := os.WriteFile(path, []byte("from file"), 0o644); err != nil {
		t.Fatal(err)
	}
	if s, err := readInput(Request{TextFile: path}); err != nil || s != "from file" {
		t.Errorf("file = %q,%v", s, err)
	}
}

func TestParseDuration(t *testing.T) {
	if got := parseDuration("estimated duration: 1.172063 sec\n"); got != 1.172063 {
		t.Errorf("duration = %v", got)
	}
	if got := parseDuration("no duration here"); got != 0 {
		t.Errorf("missing duration = %v", got)
	}
}

// TestSpeak synthesises a real file. Skips where `say` is unavailable.
func TestSpeak(t *testing.T) {
	eng := New()
	if eng.Say == "" {
		t.Skip("macOS say not available")
	}
	dir := t.TempDir()
	res, err := eng.Speak(context.Background(), Request{
		Text:   "hello from the voice tool",
		Out:    filepath.Join(dir, "hello.aiff"),
		Format: FormatAIFF,
		Play:   false,
		Wait:   true,
	})
	if err != nil {
		t.Fatalf("Speak: %v", err)
	}
	if res.Bytes == 0 {
		t.Errorf("empty output file: %+v", res)
	}
	if _, err := os.Stat(res.File); err != nil {
		t.Errorf("stat output: %v", err)
	}
	if res.DurationSec <= 0 && eng.Afinfo != "" {
		t.Errorf("expected duration, got %+v", res)
	}
}

func TestSpeakConvertedFormat(t *testing.T) {
	eng := New()
	if eng.Say == "" {
		t.Skip("macOS say not available")
	}
	if eng.Afconvert == "" {
		t.Skip("afconvert not available")
	}
	out := filepath.Join(t.TempDir(), "hello.wav")
	res, err := eng.Speak(context.Background(), Request{
		Text: "hello", Out: out, Format: FormatWAV, Play: false,
	})
	if err != nil {
		t.Fatalf("Speak wav: %v", err)
	}
	if info, err := os.Stat(out); err != nil || info.Size() == 0 {
		t.Fatalf("wav output: %v %+v", err, info)
	}
	if res.Format != FormatWAV {
		t.Errorf("format = %q", res.Format)
	}
}

func TestVoicesIntegration(t *testing.T) {
	eng := New()
	if eng.Say == "" {
		t.Skip("macOS say not available")
	}
	vs, err := eng.Voices(context.Background())
	if err != nil {
		t.Fatalf("Voices: %v", err)
	}
	if len(vs) == 0 {
		t.Fatal("expected at least one voice")
	}
}
