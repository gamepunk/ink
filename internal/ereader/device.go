package ereader

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Brand identifies an e-reader manufacturer.
type Brand string

const (
	BrandKindle     Brand = "kindle"
	BrandKobo       Brand = "kobo"
	BrandPocketBook Brand = "pocketbook"
	BrandBoox       Brand = "boox"
	BrandUnknown    Brand = "unknown"
)

// Device represents a connected e-reader.
type Device interface {
	Brand() Brand
	Path() string
	Model() string
	ModelKey() string
	Generation() string
	Firmware() string
	Serial() string
	Battery() int  // percentage, -1 unknown
	Storage() StorageInfo
}

// StorageInfo holds storage capacity.
type StorageInfo struct {
	Free  uint64
	Total uint64
}

func (s StorageInfo) String() string {
	if s.Total == 0 {
		return "unknown"
	}
	freeGB := float64(s.Free) / (1024 * 1024 * 1024)
	totalGB := float64(s.Total) / (1024 * 1024 * 1024)
	return fmt.Sprintf("%.1f GB free / %.1f GB total", freeGB, totalGB)
}

// BrandInfo describes a known e-reader brand + mount paths.
type BrandInfo struct {
	Brand     Brand
	Name      string
	MountDirs []string // platform-specific mount directories
	ProbeDir  string   // directory that must exist to confirm this brand
}

// KnownBrands lists supported brands with detection info.
func KnownBrands() []BrandInfo {
	return []BrandInfo{
		{
			Brand:    BrandKindle,
			Name:     "Kindle",
			ProbeDir: "documents",
			MountDirs: kindleMounts(),
		},
		{
			Brand:    BrandKobo,
			Name:     "Kobo",
			ProbeDir: ".kobo",
			MountDirs: koboMounts(),
		},
	}
}

// Detect scans connected volumes and returns the first recognized e-reader.
func Detect() (Device, error) {
	brands := KnownBrands()

	// Scan all brand mount paths
	for _, b := range brands {
		for _, path := range b.MountDirs {
			if _, err := os.Stat(filepath.Join(path, b.ProbeDir)); err == nil {
				// Found a device — create the appropriate Device
				return newDevice(b.Brand, path)
			}
		}
	}

	return nil, fmt.Errorf("no e-reader found; connect via USB")
}

// DetectByPath detects a specific e-reader at the given path.
func DetectByPath(path string) (Device, error) {
	brands := KnownBrands()
	for _, b := range brands {
		if _, err := os.Stat(filepath.Join(path, b.ProbeDir)); err == nil {
			return newDevice(b.Brand, path)
		}
	}
	return nil, fmt.Errorf("not a recognized e-reader: %s", path)
}

// newDevice creates a Device implementation for the given brand.
func newDevice(brand Brand, path string) (Device, error) {
	switch brand {
	case BrandKindle:
		return NewKindleDevice(path)
	case BrandKobo:
		return NewKoboDevice(path)
	default:
		return nil, fmt.Errorf("unsupported brand: %s", brand)
	}
}

// FindAll returns all connected e-readers.
func FindAll() []Device {
	var devices []Device
	for _, b := range KnownBrands() {
		for _, path := range b.MountDirs {
			if _, err := os.Stat(filepath.Join(path, b.ProbeDir)); err == nil {
				d, err := newDevice(b.Brand, path)
				if err == nil {
					devices = append(devices, d)
				}
			}
		}
	}
	return devices
}

// mount path helpers

func kindleMounts() []string {
	return volumePaths("Kindle", "KINDLE")
}

func koboMounts() []string {
	return volumePaths("KOBOeReader", "kobo")
}

func volumePaths(names ...string) []string {
	switch runtime.GOOS {
	case "darwin":
		var paths []string
		for _, n := range names {
			paths = append(paths,
				"/Volumes/"+n,
				"/Volumes/"+n+" 1",
				"/Volumes/"+n+" 2",
			)
		}
		return paths
	case "linux":
		user := os.Getenv("USER")
		var paths []string
		for _, n := range names {
			paths = append(paths,
				"/media/"+n,
				"/media/"+strings.ToLower(n),
				"/mnt/"+n,
			)
			if user != "" {
				paths = append(paths, "/run/media/"+user+"/"+n)
			}
		}
		return paths
	case "windows":
		return []string{"D:\\", "E:\\", "F:\\", "G:\\"}
	default:
		return nil
	}
}
