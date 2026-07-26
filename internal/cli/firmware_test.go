package cli

import (
	"io"
	"os"
	"testing"
)

func TestResolveModelKeyUnknown(t *testing.T) {
	if _, _, err := resolveModelKey("not-a-real-model-key"); err == nil {
		t.Fatal("resolveModelKey with a bogus --model value should return an error")
	}
}

func TestResolveModelKeyKnown(t *testing.T) {
	// A real key from the embedded firmware DB should resolve without
	// touching device detection at all.
	const key = "kindle_paperwhite_11th"
	gotKey, displayName, err := resolveModelKey(key)
	if err != nil {
		t.Fatalf("resolveModelKey(%q) returned error: %v", key, err)
	}
	if gotKey != key {
		t.Errorf("modelKey = %q, want %q", gotKey, key)
	}
	if displayName == "" {
		t.Error("displayName should not be empty for a known model")
	}
}

func TestDetectCurrentFirmwareWithExplicitModel(t *testing.T) {
	// When --model is given explicitly there's no single connected device
	// to read firmware off of, so this must return "unknown" without
	// attempting device detection.
	if got := detectCurrentFirmware("kindle_paperwhite_11th"); got != "unknown" {
		t.Errorf("detectCurrentFirmware(explicit model) = %q, want %q", got, "unknown")
	}
}

// withStdin temporarily replaces os.Stdin with the given content for the
// duration of fn, then restores it.
func withStdin(t *testing.T, content string, fn func()) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	orig := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = orig }()

	go func() {
		io.WriteString(w, content)
		w.Close()
	}()

	fn()
}

func TestReadNumberValidInput(t *testing.T) {
	withStdin(t, "3\n", func() {
		if got := readNumber(5); got != 2 { // readNumber returns a 0-based index
			t.Errorf("readNumber = %d, want %d", got, 2)
		}
	})
}

func TestReadNumberQuits(t *testing.T) {
	withStdin(t, "q\n", func() {
		if got := readNumber(5); got != -1 {
			t.Errorf("readNumber(%q) = %d, want -1", "q", got)
		}
	})
}

func TestReadNumberRetriesOnInvalidInput(t *testing.T) {
	// "bogus" and "99" (out of range) should both be rejected before the
	// valid "2" is accepted. This is the loop-vs-recursion fix: this used
	// to add a stack frame per rejected line.
	withStdin(t, "bogus\n99\n2\n", func() {
		if got := readNumber(5); got != 1 {
			t.Errorf("readNumber = %d, want %d", got, 1)
		}
	})
}

func TestReadNumberEmptyLineQuits(t *testing.T) {
	// Closed/empty stdin reads back as "", which readNumber treats the
	// same as an explicit "q" rather than looping forever.
	withStdin(t, "", func() {
		if got := readNumber(5); got != -1 {
			t.Errorf("readNumber(EOF) = %d, want -1", got)
		}
	})
}

func TestColorEnabledRespectsNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if colorEnabled() {
		t.Error("colorEnabled() = true with NO_COLOR set, want false")
	}
}
