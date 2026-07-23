package ebook

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// UnpackAZW3 extracts HTML content from an AZW3 file.
func UnpackAZW3(path, outDir string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}
	raw := string(data)
	htmlIdx := 0
	start := 0
	for {
		i := strings.Index(raw[start:], "<html")
		if i == -1 {
			break
		}
		start += i
		end := strings.Index(raw[start:], "</html>")
		if end == -1 {
			break
		}
		end += start + 7
		chunk := raw[start:end]
		fname := fmt.Sprintf("%s/page_%d.html", outDir, htmlIdx)
		if err := os.WriteFile(fname, []byte(chunk), 0644); err != nil {
			return err
		}
		htmlIdx++
		start = end
	}
	return nil
}

// UnpackMOBI dumps raw content from a MOBI file.
func UnpackMOBI(path, outDir string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}
	return os.WriteFile(outDir+"/raw_content.txt", data, 0644)
}

// CleanOrphans removes orphaned .sdr folders from a Kindle documents directory.
func CleanOrphans(kindlePath string) (int, error) {
	docDir := kindlePath + "/documents"
	if _, err := os.Stat(docDir); os.IsNotExist(err) {
		return 0, fmt.Errorf("not a Kindle drive: %s", kindlePath)
	}

	entries, err := os.ReadDir(docDir)
	if err != nil {
		return 0, fmt.Errorf("reading documents: %w", err)
	}

	cleaned := 0
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), ".sdr") {
			bookName := strings.TrimSuffix(e.Name(), ".sdr")
			found := false
			for _, e2 := range entries {
				if !e2.IsDir() && strings.HasPrefix(e2.Name(), bookName+".") {
					found = true
					break
				}
			}
			if !found {
				if err := os.RemoveAll(docDir + "/" + e.Name()); err != nil {
					return cleaned, err
				}
				cleaned++
			}
		}
	}
	return cleaned, nil
}

// FindImages extracts <img> tag references from HTML.
func FindImages(html string) []string {
	var imgs []string
	for {
		idx := strings.Index(html, "<img")
		if idx == -1 {
			break
		}
		end := strings.Index(html[idx:], ">")
		if end == -1 {
			break
		}
		imgs = append(imgs, html[idx:idx+end+1])
		html = html[idx+end+1:]
	}
	return imgs
}

// DetermineUnpackType returns the format type of an ebook file.
func DetermineUnpackType(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".azw3", ".azw":
		return "azw3"
	case ".mobi":
		return "mobi"
	case ".kfx":
		return "kfx"
	default:
		return "unknown"
	}
}
