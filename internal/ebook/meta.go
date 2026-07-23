package ebook

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Metadata holds EPUB book metadata.
type Metadata struct {
	Title       string
	Creator     string   // author
	Publisher   string
	Date        string
	Language    string
	Description string
	Identifier  string   // ISBN or UUID
	Subjects    []string
	CoverImage  string   // path inside EPUB
}

// OPF XML structures for parsing.
type opfPackage struct {
	XMLName  xml.Name  `xml:"package"`
	Metadata opfMeta   `xml:"metadata"`
	Manifest opfManifest `xml:"manifest"`
}

type opfMeta struct {
	Title       []string `xml:"title"`
	Creator     []string `xml:"creator"`
	Publisher   []string `xml:"publisher"`
	Date        []string `xml:"date"`
	Language    []string `xml:"language"`
	Description []string `xml:"description"`
	Identifier  []opfID   `xml:"identifier"`
	Subject     []string `xml:"subject"`
	Meta        []opfMetaField `xml:"meta"`
}

type opfID struct {
	ID     string `xml:"id,attr"`
	Scheme string `xml:"scheme,attr,omitempty"`
	Value  string `xml:",chardata"`
}

type opfMetaField struct {
	Name    string `xml:"name,attr"`
	Content string `xml:"content,attr"`
}

type opfManifest struct {
	Items []opfItem `xml:"item"`
}

type opfItem struct {
	ID         string `xml:"id,attr"`
	Href       string `xml:"href,attr"`
	MediaType  string `xml:"media-type,attr"`
	Properties string `xml:"properties,attr,omitempty"`
}

// ReadMetadata extracts metadata from an EPUB file.
func ReadMetadata(epubPath string) (*Metadata, error) {
	opfData, opfPath, err := readOPF(epubPath)
	if err != nil {
		return nil, err
	}

	var pkg opfPackage
	if err := xml.Unmarshal(opfData, &pkg); err != nil {
		return nil, fmt.Errorf("parsing OPF: %w", err)
	}

	m := &Metadata{}
	if len(pkg.Metadata.Title) > 0 {
		m.Title = pkg.Metadata.Title[0]
	}
	if len(pkg.Metadata.Creator) > 0 {
		m.Creator = pkg.Metadata.Creator[0]
	}
	if len(pkg.Metadata.Publisher) > 0 {
		m.Publisher = pkg.Metadata.Publisher[0]
	}
	if len(pkg.Metadata.Date) > 0 {
		m.Date = pkg.Metadata.Date[0]
	}
	if len(pkg.Metadata.Language) > 0 {
		m.Language = pkg.Metadata.Language[0]
	}
	if len(pkg.Metadata.Description) > 0 {
		m.Description = pkg.Metadata.Description[0]
	}
	if len(pkg.Metadata.Identifier) > 0 {
		for _, id := range pkg.Metadata.Identifier {
			if id.Scheme == "ISBN" || strings.HasPrefix(id.Value, "urn:isbn:") {
				m.Identifier = strings.TrimPrefix(id.Value, "urn:isbn:")
				break
			}
		}
		if m.Identifier == "" {
			m.Identifier = pkg.Metadata.Identifier[0].Value
		}
	}
	m.Subjects = pkg.Metadata.Subject

	// Find cover image
	baseDir := filepath.Dir(opfPath)
	if baseDir == "." {
		baseDir = ""
	}
	for _, item := range pkg.Manifest.Items {
		if item.Properties == "cover-image" || item.ID == "cover-image" || item.ID == "cover" {
			href := item.Href
			if baseDir != "" {
				href = baseDir + "/" + href
			}
			m.CoverImage = href
			break
		}
	}

	return m, nil
}

// SetMetadata updates metadata in an EPUB and writes to outPath.
func SetMetadata(epubPath, outPath string, updates map[string]string) error {
	opfData, opfPath, err := readOPF(epubPath)
	if err != nil {
		return err
	}

	// Parse and modify
	var pkg opfPackage
	if err := xml.Unmarshal(opfData, &pkg); err != nil {
		return fmt.Errorf("parsing OPF: %w", err)
	}

	if title, ok := updates["title"]; ok {
		if len(pkg.Metadata.Title) > 0 {
			pkg.Metadata.Title[0] = title
		} else {
			pkg.Metadata.Title = []string{title}
		}
	}
	if author, ok := updates["author"]; ok {
		if len(pkg.Metadata.Creator) > 0 {
			pkg.Metadata.Creator[0] = author
		} else {
			pkg.Metadata.Creator = []string{author}
		}
	}

	newOPF, err := xml.MarshalIndent(pkg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling OPF: %w", err)
	}
	// Add XML header
	newOPF = append([]byte(xml.Header), newOPF...)

	// Rebuild EPUB with updated OPF
	return rebuildEPUB(epubPath, outPath, opfPath, newOPF)
}

func readOPF(epubPath string) ([]byte, string, error) {
	r, err := zip.OpenReader(epubPath)
	if err != nil {
		return nil, "", fmt.Errorf("opening EPUB: %w", err)
	}
	defer r.Close()

	// Find container.xml to locate OPF
	var opfPath string
	for _, f := range r.File {
		if f.Name == "META-INF/container.xml" {
			rc, err := f.Open()
			if err != nil {
				continue
			}
			data, _ := io.ReadAll(rc)
			rc.Close()
			// Extract rootfile full-path
			idx := strings.Index(string(data), `full-path="`)
			if idx == -1 {
				continue
			}
			start := idx + 11
			end := strings.Index(string(data[start:]), `"`)
			if end == -1 {
				continue
			}
			opfPath = string(data[start : start+end])
			break
		}
	}

	if opfPath == "" {
		return nil, "", fmt.Errorf("OPF not found in container.xml")
	}

	// Read OPF content
	for _, f := range r.File {
		if f.Name == opfPath {
			rc, err := f.Open()
			if err != nil {
				return nil, "", err
			}
			data, err := io.ReadAll(rc)
			rc.Close()
			return data, opfPath, err
		}
	}

	return nil, "", fmt.Errorf("OPF file %s not found", opfPath)
}

func rebuildEPUB(srcPath, dstPath, opfPath string, newOPF []byte) error {
	r, err := zip.OpenReader(srcPath)
	if err != nil {
		return err
	}
	defer r.Close()

	w, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer w.Close()
	zw := zip.NewWriter(w)
	defer zw.Close()

	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			return err
		}

		if f.Name == opfPath {
			// Replace OPF
			hdr := f.FileHeader
			fw, err := zw.CreateHeader(&hdr)
			if err != nil {
				rc.Close()
				return err
			}
			fw.Write(newOPF)
		} else {
			data, err := io.ReadAll(rc)
			if err != nil {
				rc.Close()
				return err
			}
			fw, err := zw.CreateHeader(&f.FileHeader)
			if err != nil {
				rc.Close()
				return err
			}
			fw.Write(data)
		}
		rc.Close()
	}

	return nil
}
