package kindle

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	tests := []struct{ a, b string; want int }{
		{"5.16.2", "5.16.1", 1},
		{"5.16.2", "5.16.2", 0},
		{"5.15.1", "5.16.2", -1},
		{"5.16.2.1.1", "5.16.2", 1},
		{"5.9.7", "5.10.1", -1},
		{"5.13.6", "5.16.2.1.1", -1},
		{"5.17.1", "5.16.2.1.1", 1},
	}
	for _, tc := range tests {
		got := compareVersions(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestCheckFirmware(t *testing.T) {
	// Up to date
	latest, avail := CheckFirmware("kindle_paperwhite_11th", "5.19.2")
	if avail {
		t.Error("expected no update for same version")
	}
	if latest != "5.19.2" {
		t.Errorf("latest = %q, want 5.19.2", latest)
	}

	// Older version
	latest, avail = CheckFirmware("kindle_paperwhite_11th", "5.15.1")
	if !avail {
		t.Error("expected update available")
	}
	if latest != "5.19.2" {
		t.Errorf("latest = %q, want 5.19.2", latest)
	}

	// Unknown model
	_, avail = CheckFirmware("unknown_xxx", "1.0")
	if avail {
		t.Error("expected false for unknown model")
	}
}

func TestParseVersion(t *testing.T) {
	tests := []struct{ in string; want []int }{
		{"5.16.2.1.1", []int{5, 16, 2, 1, 1}},
		{"5.13.6", []int{5, 13, 6}},
		{"1.0", []int{1, 0}},
	}
	for _, tc := range tests {
		got := parseVersion(tc.in)
		if len(got) != len(tc.want) {
			t.Errorf("parseVersion(%q) len = %d, want %d", tc.in, len(got), len(tc.want))
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("parseVersion(%q)[%d] = %d, want %d", tc.in, i, got[i], tc.want[i])
			}
		}
	}
}

func TestListFirmware(t *testing.T) {
	list := ListFirmware()
	if len(list) == 0 {
		t.Error("ListFirmware returned empty")
	}
	// Verify groups are clustered and within-group order is newer first
	var lastGroup string
	var lastOrder int
	for _, item := range list {
		e := firmwareDB[item.Key]
		g := e.Group
		o := e.Order
		if g != lastGroup {
			lastGroup = g
			lastOrder = 0
		}
		if o < lastOrder {
			t.Errorf("order mismatch in group %s: %s(order=%d) before predecessor(order=%d)",
				g, item.Model, o, lastOrder)
		}
		lastOrder = o
	}
}

func TestFirmwareDownload(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "test.bin")

	// Test with a URL that should fail gracefully
	err := DownloadFirmware("https://example.com/not-found.bin", out)
	if err == nil {
		t.Error("expected error for invalid URL")
	}

	if _, statErr := os.Stat(out); statErr == nil {
		os.Remove(out)
	}
}

func TestFirmwarePageURL(t *testing.T) {
	url := FirmwarePageURL("kindle_paperwhite_11th", "")
	if url == "" {
		t.Error("expected firmware page URL for known model")
	}

	url = FirmwarePageURL("unknown_model", "")
	if url != "" {
		t.Error("expected empty URL for unknown model")
	}

	// Test specific version
	url = FirmwarePageURL("kindle_paperwhite_11th", "5.19.2")
	if url == "" {
		t.Error("expected URL for specific version")
	}
}
