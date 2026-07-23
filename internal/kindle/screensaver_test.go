package kindle

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenScreensaver(t *testing.T) {
	// Find a font
	fontPath := findTestFont(t)
	if fontPath == "" {
		t.Skip("no system font available")
	}

	dir := t.TempDir()
	out := filepath.Join(dir, "test.png")

	if err := GenScreensaver("Hello", "dark", fontPath, out); err != nil {
		t.Fatalf("GenScreensaver: %v", err)
	}

	info, err := os.Stat(out)
	if err != nil {
		t.Fatalf("output not found: %v", err)
	}
	if info.Size() < 100 {
		t.Errorf("PNG file too small: %d bytes", info.Size())
	}
}

func TestGenScreensaverStyles(t *testing.T) {
	fontPath := findTestFont(t)
	if fontPath == "" {
		t.Skip("no system font available")
	}

	dir := t.TempDir()
	for _, style := range []string{"dark", "light", "warm"} {
		out := filepath.Join(dir, style+".png")
		if err := GenScreensaver("Test", style, fontPath, out); err != nil {
			t.Fatalf("GenScreensaver(%s): %v", style, err)
		}
	}
}

func findTestFont(t *testing.T) string {
	t.Helper()
	// Try common font paths
	candidates := []string{
		"/System/Library/Fonts/Georgia.ttf",
		"/System/Library/Fonts/Supplemental/Georgia.ttf",
		"/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}
