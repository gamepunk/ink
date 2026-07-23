package ebook

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"strings"
)

// ExtractCover finds and extracts the cover image from an EPUB.
func ExtractCover(epubPath, outPath string) error {
	r, err := zip.OpenReader(epubPath)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", epubPath, err)
	}
	defer r.Close()

	for _, f := range r.File {
		ln := strings.ToLower(f.Name)
		if strings.Contains(ln, "cover") && (strings.HasSuffix(ln, ".jpg") || strings.HasSuffix(ln, ".jpeg") || strings.HasSuffix(ln, ".png")) {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			data, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return err
			}
			return os.WriteFile(outPath, data, 0644)
		}
	}
	return fmt.Errorf("no cover image found in EPUB")
}

// ReplaceCover replaces the cover image in an EPUB.
func ReplaceCover(epubPath, imgPath, outPath string) error {
	imgData, err := os.ReadFile(imgPath)
	if err != nil {
		return fmt.Errorf("cannot read %s: %w", imgPath, err)
	}

	r, err := zip.OpenReader(epubPath)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", epubPath, err)
	}
	defer r.Close()

	w, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer w.Close()
	zw := zip.NewWriter(w)
	defer zw.Close()

	ext := "jpeg"
	if strings.HasSuffix(strings.ToLower(imgPath), ".png") {
		ext = "png"
	}
	coverName := "cover." + ext

	for _, f := range r.File {
		ln := strings.ToLower(f.Name)
		if strings.Contains(ln, "cover") && (strings.HasSuffix(ln, ".jpg") || strings.HasSuffix(ln, ".jpeg") || strings.HasSuffix(ln, ".png")) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return err
		}
		fw, err := zw.CreateHeader(&f.FileHeader)
		if err != nil {
			return err
		}
		if _, err := fw.Write(data); err != nil {
			return err
		}
	}

	hdr := zip.FileHeader{Name: "OEBPS/" + coverName}
	fw, err := zw.CreateHeader(&hdr)
	if err != nil {
		return err
	}
	if _, err := fw.Write(imgData); err != nil {
		return err
	}
	return nil
}
