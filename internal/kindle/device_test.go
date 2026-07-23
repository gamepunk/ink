package kindle

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectDevice(t *testing.T) {
	dir := t.TempDir()

	// Create fake Kindle structure
	os.MkdirAll(filepath.Join(dir, "documents"), 0755)
	os.MkdirAll(filepath.Join(dir, "system", ".assets"), 0755)

	deviceInfo := `deviceType=kindle_paperwhite_11th
serial=G001XX1234567890
`
	os.WriteFile(filepath.Join(dir, "system", "device.info"), []byte(deviceInfo), 0644)
	os.WriteFile(filepath.Join(dir, "system", "version.txt"), []byte("5.16.2.1.1\n"), 0644)

	info, err := DetectDevice(dir)
	if err != nil {
		t.Fatalf("DetectDevice: %v", err)
	}

	if info.Model != "Kindle Paperwhite" {
		t.Errorf("Model = %q, want %q", info.Model, "Kindle Paperwhite")
	}
	if info.ModelKey != "kindle_paperwhite_11th" {
		t.Errorf("ModelKey = %q, want %q", info.ModelKey, "kindle_paperwhite_11th")
	}
	if info.Generation != "11th Gen (2021)" {
		t.Errorf("Generation = %q, want %q", info.Generation, "11th Gen (2021)")
	}
	if info.Firmware != "5.16.2.1.1" {
		t.Errorf("Firmware = %q, want %q", info.Firmware, "5.16.2.1.1")
	}
	if info.Serial != "G001XX1234567890" {
		t.Errorf("Serial = %q, want %q", info.Serial, "G001XX1234567890")
	}
	if info.Path != dir {
		t.Errorf("Path = %q, want %q", info.Path, dir)
	}

	t.Logf("Model: %s", info.Model)
	t.Logf("Generation: %s", info.Generation)
	t.Logf("Firmware: %s", info.Firmware)
	t.Logf("Serial: %s", info.Serial)
	t.Logf("Storage: %s", info.Storage.String())
}

func TestDetectDeviceNotKindle(t *testing.T) {
	dir := t.TempDir()
	// No documents/ folder
	_, err := DetectDevice(dir)
	if err == nil {
		t.Error("expected error for non-Kindle path")
	}
}
