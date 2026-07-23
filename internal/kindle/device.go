package kindle

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DeviceInfo holds information about a connected Kindle.
type DeviceInfo struct {
	Path       string // mount path
	Model      string // human-readable model name
	ModelKey   string // internal key for firmware/DB lookups
	Generation string // e.g. "11th Gen"
	Firmware   string // firmware version
	Storage    StorageInfo
	Serial     string
	Battery    int // percentage, -1 if unknown
}

// StorageInfo holds storage capacity information.
type StorageInfo struct {
	Free uint64 // bytes
	Total uint64 // bytes
}

// DeviceInfo holds information about a connected Kindle.
// DetectDevice probes a mounted Kindle path and returns device information.
func DetectDevice(mountPath string) (*DeviceInfo, error) {
	info := &DeviceInfo{Path: mountPath}

	// Verify it looks like a Kindle
	docDir := filepath.Join(mountPath, "documents")
	if _, err := os.Stat(docDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("not a Kindle drive: %s (missing documents/ folder)", mountPath)
	}

	// Try to read firmware version
	info.Firmware = readFirmwareVersion(mountPath)

	// Try to detect model
	info.detectModel(mountPath)

	// Try to detect battery level
	info.detectBattery(mountPath)

	// Get storage info
	info.detectStorage(mountPath)

	return info, nil
}

func readFirmwareVersion(mountPath string) string {
	// Common locations for firmware/version info
	paths := []string{
		filepath.Join(mountPath, "system", "version.txt"),
		filepath.Join(mountPath, "system", "build.properties"),
		filepath.Join(mountPath, "version.txt"),
	}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		content := string(data)
		// Look for version patterns like "5.16.2.1.1" or "Kindle 5.16.2"
		for _, line := range strings.Split(content, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "5.") || strings.Contains(line, "firmware") {
				return line
			}
		}
		// Return first non-empty trimmed line as fallback
		lines := strings.Split(strings.TrimSpace(content), "\n")
		if len(lines) > 0 && lines[0] != "" {
			return lines[0]
		}
	}
	return "unknown"
}

func (d *DeviceInfo) detectModel(mountPath string) {
	// Try to read from known info files
	infoPaths := []string{
		filepath.Join(mountPath, "system", "device.info"),
		filepath.Join(mountPath, "system", ".assets", "device.info"),
	}

	for _, p := range infoPaths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		content := string(data)
		for _, line := range strings.Split(content, "\n") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				val := strings.TrimSpace(parts[1])
				switch key {
				case "model", "Model", "deviceType":
					key := strings.ToLower(val)
					model, gen, _, _ := ModelInfo(key)
					if model != key {
						d.Model = model
						d.ModelKey = key
						d.Generation = gen
					} else {
						d.Model = val
					}
				case "serial", "Serial", "serialNumber":
					d.Serial = val
				}
			}
		}
		if d.Model != "" {
			return
		}
	}

	// Fallback: try to guess by checking for model-specific files/dirs
	d.guessModel(mountPath)

	if d.Model == "" {
		d.Model = "Kindle (unknown model)"
	}
}

func (d *DeviceInfo) guessModel(mountPath string) {
	// Probe for model-specific markers
	systemDir := filepath.Join(mountPath, "system")
	entries, err := os.ReadDir(systemDir)
	if err != nil {
		return
	}

	// .notion directory exists on newer Kindles (Paperwhite 5+, Scribe, etc.)
	// This is a heuristic - not 100% reliable
	hasAssets := false
	for _, e := range entries {
		name := strings.ToLower(e.Name())
		if name == ".assets" {
			hasAssets = true
		}
	}

	// Check documents folder for clues (e.g., Scribe has "notebooks/")
	docEntries, _ := os.ReadDir(filepath.Join(mountPath, "documents"))
	hasNotebooks := false
	if docEntries != nil {
		for _, e := range docEntries {
			if strings.ToLower(e.Name()) == "notebooks" {
				hasNotebooks = true
			}
		}
	}

	if hasNotebooks {
		d.Model = "Kindle Scribe"
		d.Generation = "1st Gen (2022)"
	} else if hasAssets {
		d.Model = "Kindle (5.x firmware)"
		d.Generation = "unknown"
	}
}

func (d *DeviceInfo) detectBattery(mountPath string) {
	d.Battery = -1

	// Common locations where Kindle may expose battery level
	paths := []string{
		filepath.Join(mountPath, "system", "battery_level"),
		filepath.Join(mountPath, "system", ".battery"),
		filepath.Join(mountPath, "system", "battery"),
		filepath.Join(mountPath, "battery"),
	}

	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		content := strings.TrimSpace(string(data))
		// Parse percentage: plain number or "85%" format
		content = strings.TrimSuffix(content, "%")
		var level int
		if _, err := fmt.Sscanf(content, "%d", &level); err == nil && level >= 0 && level <= 100 {
			d.Battery = level
			return
		}
	}
}

func (d *DeviceInfo) detectStorage(mountPath string) {
	d.Storage.Free, d.Storage.Total = diskUsage(mountPath)
}

// FormatStorage returns a human-readable storage string.
func (s StorageInfo) String() string {
	if s.Total == 0 {
		return "unknown"
	}
	totalGB := float64(s.Total) / (1024 * 1024 * 1024)
	freeGB := float64(s.Free) / (1024 * 1024 * 1024)
	return fmt.Sprintf("%.1f GB free / %.1f GB total", freeGB, totalGB)
}
