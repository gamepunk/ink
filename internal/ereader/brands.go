package ereader

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/gamepunk/ink-cli/internal/kindle"
)

// kindleDevice wraps the kindle package's device detection.
type kindleDevice struct {
	path     string
	internal *kindle.DeviceInfo
}

// NewKindleDevice creates a Device for a connected Kindle.
func NewKindleDevice(path string) (Device, error) {
	info, err := kindle.DetectDevice(path)
	if err != nil {
		return nil, err
	}
	return &kindleDevice{path: path, internal: info}, nil
}

func (d *kindleDevice) Brand() Brand         { return BrandKindle }
func (d *kindleDevice) Path() string          { return d.path }
func (d *kindleDevice) Model() string         { return d.internal.Model }
func (d *kindleDevice) ModelKey() string      { return d.internal.ModelKey }
func (d *kindleDevice) Generation() string    { return d.internal.Generation }
func (d *kindleDevice) Firmware() string      { return d.internal.Firmware }
func (d *kindleDevice) Serial() string        { return d.internal.Serial }
func (d *kindleDevice) Battery() int          { return d.internal.Battery }
func (d *kindleDevice) Storage() StorageInfo  {
	return StorageInfo{Free: d.internal.Storage.Free, Total: d.internal.Storage.Total}
}

// Kindle-specific helpers kept for backwards compat in kindle package.

// Kobo device implementation based on public documentation.

type koboDevice struct {
	path     string
	firmware string
	model    string
}

// NewKoboDevice creates a Device for a connected Kobo.
func NewKoboDevice(path string) (Device, error) {
	kd := &koboDevice{path: path}

	// Read firmware version from .kobo/version
	versionPath := filepath.Join(path, ".kobo", "version")
	if data, err := os.ReadFile(versionPath); err == nil {
		kd.firmware = strings.TrimSpace(string(data))
	}

	// Kobo model detection: check for known hardware markers
	kd.detectModel()

	return kd, nil
}

func (d *koboDevice) Brand() Brand        { return BrandKobo }
func (d *koboDevice) Path() string         { return d.path }
func (d *koboDevice) Model() string        { return d.model }
func (d *koboDevice) ModelKey() string     { return "" }
func (d *koboDevice) Generation() string   { return "" }
func (d *koboDevice) Firmware() string     { return d.firmware }
func (d *koboDevice) Serial() string       { return "" }
func (d *koboDevice) Battery() int         { return -1 }
func (d *koboDevice) Storage() StorageInfo { return diskUsage(d.path) }

func (d *koboDevice) detectModel() {
	// Kobo models are identifiable by hardware config files.
	// Check .kobo/Kobo/Kobo eReader.conf or similar.
	confPath := filepath.Join(d.path, ".kobo", "Kobo", "Kobo eReader.conf")
	data, err := os.ReadFile(confPath)
	if err != nil {
		d.model = "Kobo (unknown model)"
		return
	}

	content := string(data)
	// Look for known model strings
	modelPatterns := map[string]string{
		"libra_colour":   "Kobo Libra Colour",
		"libra2":         "Kobo Libra 2",
		"libra":          "Kobo Libra H2O",
		"clara_colour":   "Kobo Clara Colour",
		"clara2e":        "Kobo Clara 2E",
		"clara_hd":       "Kobo Clara HD",
		"sage":           "Kobo Sage",
		"elipsa2e":       "Kobo Elipsa 2E",
		"elipsa":         "Kobo Elipsa",
		"forma":          "Kobo Forma",
		"aura_one":       "Kobo Aura ONE",
		"aura_h2o":       "Kobo Aura H2O",
		"n437":           "Kobo Nia",
		"n249":           "Kobo Clara HD",
		"n306":           "Kobo Libra H2O",
		"dragon":         "Kobo Aura HD",
		"phoenix":        "Kobo Aura",
		"nova":           "Kobo Aura H2O Edition 2",
		"snow":           "Kobo Aura Edition 2",
		"daylight":       "Kobo Aura ONE",
		"europa":         "Kobo Nia",
		"io":             "Kobo Forma",
		"cadmus":         "Kobo Libra 2",
		"goldfinch":      "Kobo Clara 2E",
		"cadmus_note":    "Kobo Elipsa",
	}

	lower := strings.ToLower(content)
	for key, name := range modelPatterns {
		if strings.Contains(lower, key) {
			d.model = name
			return
		}
	}

	d.model = "Kobo (unknown model)"
}

// diskUsage gets free/total bytes for a path.
func diskUsage(path string) StorageInfo {
	free, total := diskUsageUnix(path)
	return StorageInfo{Free: free, Total: total}
}

// Separate file for unix-specific syscall to keep this file clean.
