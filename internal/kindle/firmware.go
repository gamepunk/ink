package kindle

import (
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"time"

	"gopkg.in/yaml.v3"
)

//go:embed kindle.yaml
var firmwareData []byte

type firmwareVersion struct {
	Version string `yaml:"version"`
	URL     string `yaml:"url"`
}

type firmwareEntry struct {
	Key        string            `yaml:"key"`
	Model      string            `yaml:"model"`
	Gen        string            `yaml:"gen"`
	Group      string            `yaml:"group"`
	Order      int               `yaml:"order"`
	Resolution string            `yaml:"resolution"`
	DPI        int               `yaml:"dpi"`
	Versions   []firmwareVersion `yaml:"versions"`
}

// firmwareDB is loaded once from embedded YAML.
var firmwareDB = func() map[string]firmwareEntry {
	var entries []firmwareEntry
	if err := yaml.Unmarshal(firmwareData, &entries); err != nil {
		panic("invalid kindle.yaml: " + err.Error())
	}
	db := make(map[string]firmwareEntry, len(entries))
	for _, e := range entries {
		db[e.Key] = e
	}
	return db
}()

// FirmwareEntry is a model+firmware pair for listing.
type FirmwareEntry struct {
	Key     string
	Model   string
	Version string
}

// CheckFirmware compares installed vs latest known firmware version.
func CheckFirmware(modelKey, currentVersion string) (latestVersion string, updateAvailable bool) {
	e, ok := firmwareDB[modelKey]
	if !ok || len(e.Versions) == 0 {
		return "", false
	}
	latest := e.Versions[0].Version
	return latest, compareVersions(latest, currentVersion) > 0
}

// FirmwarePageURL returns the download URL for a given model and optional version.
// If version is empty, returns the latest.
func FirmwarePageURL(modelKey, version string) string {
	e, ok := firmwareDB[modelKey]
	if !ok || len(e.Versions) == 0 {
		return ""
	}
	if version == "" {
		return e.Versions[0].URL
	}
	for _, v := range e.Versions {
		if v.Version == version {
			return v.URL
		}
	}
	return ""
}

// ListVersions returns all known firmware versions for a model.
func ListVersions(modelKey string) []firmwareVersion {
	e, ok := firmwareDB[modelKey]
	if !ok {
		return nil
	}
	return e.Versions
}

// GetModelInfo returns the human-readable name for a model key.
func GetModelInfo(modelKey string) (model, gen string) {
	e, ok := firmwareDB[modelKey]
	if !ok {
		return modelKey, ""
	}
	return e.Model, e.Gen
}

// AllEntries returns a copy of the firmware database (key → entry).
func AllEntries() map[string]firmwareEntry {
	out := make(map[string]firmwareEntry, len(firmwareDB))
	for k, v := range firmwareDB {
		out[k] = v
	}
	return out
}

// ModelInfo returns full display info for a model key (used by device detection).
func ModelInfo(modelKey string) (model, gen, resolution string, dpi int) {
	e, ok := firmwareDB[modelKey]
	if !ok {
		return modelKey, "", "", 0
	}
	return e.Model, e.Gen, e.Resolution, e.DPI
}

// DownloadFirmware fetches a firmware .bin from a URL and saves it locally.
func DownloadFirmware(url, outPath string) error {
	client := &http.Client{
		// Firmware images are tens to hundreds of MB, so this needs to be
		// generous, but it still must be bounded — otherwise a stalled
		// connection (e.g. Amazon's CDN hanging mid-transfer) leaves `ink`
		// unresponsive forever with no way out but Ctrl+C.
		Timeout: 10 * time.Minute,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return nil
		},
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("request error: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("download failed (HTTP %d)", resp.StatusCode)
	}

	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

// groupOrder defines display ordering for model groups.
var groupOrder = map[string]int{
	"Paperwhite": 1,
	"Scribe":     2,
	"Oasis":      3,
	"Colorsoft":  4,
	"Kindle":     5,
	"Voyage":     6,
	"Touch":      7,
}

// ListFirmware returns all known firmware entries sorted by group → generation desc.
func ListFirmware() []FirmwareEntry {
	var entries []FirmwareEntry
	for key, e := range firmwareDB {
		v := ""
		if len(e.Versions) > 0 {
			v = e.Versions[0].Version
		}
		entries = append(entries, FirmwareEntry{
			Key:     key,
			Model:   e.Model + " " + e.Gen,
			Version: v,
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		gi := groupOrder[firmwareDB[entries[i].Key].Group]
		gj := groupOrder[firmwareDB[entries[j].Key].Group]
		if gi != gj {
			return gi < gj
		}
		return firmwareDB[entries[i].Key].Order < firmwareDB[entries[j].Key].Order
	})
	return entries
}

// compareVersions compares two firmware version strings.
func compareVersions(a, b string) int {
	pa := parseVersion(a)
	pb := parseVersion(b)
	for i := 0; i < len(pa) && i < len(pb); i++ {
		if pa[i] > pb[i] {
			return 1
		}
		if pa[i] < pb[i] {
			return -1
		}
	}
	if len(pa) > len(pb) {
		return 1
	}
	if len(pa) < len(pb) {
		return -1
	}
	return 0
}

func parseVersion(v string) []int {
	var parts []int
	var n int
	for _, c := range v {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		} else if c == '.' {
			parts = append(parts, n)
			n = 0
		}
	}
	if n > 0 || (len(parts) > 0 && v[len(v)-1] != '.') {
		parts = append(parts, n)
	}
	return parts
}
