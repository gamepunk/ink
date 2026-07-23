package platform

import (
	"os"
	"runtime"
	"testing"
)

func TestFindFont(t *testing.T) {
	font := FindFont()
	if font != "" {
		t.Logf("Found font: %s", font)
		if _, err := os.Stat(font); err != nil {
			t.Errorf("font not accessible: %v", err)
		}
	} else {
		t.Log("No system font found (expected on minimal systems)")
	}
}

func TestFindKindle(t *testing.T) {
	k := FindKindle()
	if k != "" {
		t.Logf("Kindle found: %s", k)
	}
}

func TestKindlePaths(t *testing.T) {
	paths := kindlePaths()
	if len(paths) == 0 {
		t.Error("kindlePaths returned empty")
	}
	for _, p := range paths {
		if p == "" {
			t.Error("kindlePaths contains empty path")
		}
	}
	t.Logf("kindlePaths for %s: %v", runtime.GOOS, paths)
}
