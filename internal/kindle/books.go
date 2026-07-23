package kindle

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// BookInfo represents an ebook file on a Kindle.
type BookInfo struct {
	Name     string    // filename
	Title    string    // inferred display name
	Path     string    // full path
	Format   string    // azw3, mobi, kfx, pdf, epub, etc.
	Size     int64     // bytes
	Modified time.Time // last modified (approximates last read)
	HasSDR   bool      // whether a .sdr folder exists
}

// ListBooks scans the documents/ directory on a Kindle and returns book info.
func ListBooks(kindlePath string) ([]BookInfo, error) {
	docDir := filepath.Join(kindlePath, "documents")
	entries, err := os.ReadDir(docDir)
	if err != nil {
		return nil, fmt.Errorf("reading documents: %w", err)
	}

	// Build set of .sdr folder base names for lookup
	sdrSet := make(map[string]bool)
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), ".sdr") {
			sdrSet[strings.TrimSuffix(e.Name(), ".sdr")] = true
		}
	}

	formats := map[string]bool{
		".azw3": true, ".azw": true, ".mobi": true, ".kfx": true,
		".pdf": true, ".epub": true, ".txt": true, ".prc": true,
		".html": true, ".htm": true, ".doc": true, ".docx": true,
	}

	var books []BookInfo
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if !formats[ext] {
			continue
		}

		info, err := e.Info()
		if err != nil {
			continue
		}

		base := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		title := sanitizeTitle(base)

		books = append(books, BookInfo{
			Name:     e.Name(),
			Title:    title,
			Path:     filepath.Join(docDir, e.Name()),
			Format:   strings.TrimPrefix(ext, "."),
			Size:     info.Size(),
			Modified: info.ModTime(),
			HasSDR:   sdrSet[base],
		})
	}

	// Sort by modified time descending (recently read first)
	sort.Slice(books, func(i, j int) bool {
		return books[i].Modified.After(books[j].Modified)
	})

	return books, nil
}

// sanitizeTitle converts a filename to a readable book title.
func sanitizeTitle(name string) string {
	// Common Amazon ID patterns: B0XXXXXXXXX, CR!..., EBOK, etc.
	name = strings.ReplaceAll(name, "_", " ")

	// Remove Amazon ASIN suffixes: "Book Title (B0XXXXXX)"
	if idx := strings.Index(name, "(B0"); idx != -1 {
		name = strings.TrimSpace(name[:idx])
	}
	// Remove EBOK suffix (with or without parens)
	if idx := strings.Index(name, "EBOK"); idx != -1 {
		name = strings.TrimSpace(name[:idx])
	}

	// Trim trailing junk
	name = strings.TrimSpace(name)
	if name == "" {
		return "(unknown)"
	}

	return name
}

// FormatSize returns a human-readable size string.
func FormatSize(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	}
}
