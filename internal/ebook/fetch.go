package ebook

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// FetchResult holds the result of a webpage fetch.
type FetchResult struct {
	Title   string
	Content string
	Domain  string
}

// FetchWebpage downloads a webpage and extracts article content.
func FetchWebpage(targetURL string) (*FetchResult, error) {
	resp, err := http.Get(targetURL)
	if err != nil {
		return nil, fmt.Errorf("fetch error: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	html := string(body)

	title := extractTag(html, "title")
	if title == "" {
		title = extractTag(html, "h1")
	}
	if title == "" {
		title = "Saved Article"
	}

	content := extractArticle(html)

	u, err := url.Parse(targetURL)
	domain := ""
	if err == nil {
		domain = u.Hostname()
	}

	return &FetchResult{
		Title:   title,
		Content: content,
		Domain:  domain,
	}, nil
}

// BuildEPUB creates an EPUB file from fetched content.
func BuildEPUB(result *FetchResult, sourceURL, outPath string) error {
	w, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer w.Close()
	zw := zip.NewWriter(w)
	defer zw.Close()

	// mimetype
	mh, err := zw.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		return err
	}
	if _, err := mh.Write([]byte("application/epub+zip")); err != nil {
		return err
	}

	// container
	ch, err := zw.CreateHeader(&zip.FileHeader{Name: "META-INF/container.xml"})
	if err != nil {
		return err
	}
	if _, err := ch.Write([]byte(`<?xml version="1.0"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)); err != nil {
		return err
	}

	titleEscaped := EscapeXML(result.Title)
	bodyEscaped := EscapeXML(result.Content)
	articleHTML := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<!DOCTYPE html><html xmlns="http://www.w3.org/1999/xhtml"><head><title>%s</title></head><body>%s</body></html>`, titleEscaped, bodyEscaped)

	ah, err := zw.CreateHeader(&zip.FileHeader{Name: "content.html"})
	if err != nil {
		return err
	}
	if _, err := ah.Write([]byte(articleHTML)); err != nil {
		return err
	}

	opf := fmt.Sprintf(`<?xml version="1.0"?>
<package version="2.0" unique-identifier="bookid" xmlns="http://www.idpf.org/2007/opf">
<metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
<dc:title>%s</dc:title><dc:creator>ink</dc:creator>
<dc:identifier id="bookid">%s</dc:identifier>
<dc:language>en</dc:language>
<dc:source>%s</dc:source>
</metadata>
<manifest><item id="html" href="content.html" media-type="application/xhtml+xml"/></manifest>
<spine><itemref idref="html"/></spine>
</package>`, titleEscaped, result.Domain+"-"+Sanitize(result.Title), sourceURL)

	oh, err := zw.CreateHeader(&zip.FileHeader{Name: "content.opf"})
	if err != nil {
		return err
	}
	if _, err := oh.Write([]byte(opf)); err != nil {
		return err
	}

	return nil
}

func extractTag(html, tag string) string {
	openTag := "<" + tag
	idx := strings.Index(strings.ToLower(html), openTag)
	if idx == -1 {
		return ""
	}
	closeIdx := strings.Index(html[idx:], ">")
	if closeIdx == -1 {
		return ""
	}
	endTag := "</" + tag
	endIdx := strings.Index(strings.ToLower(html[idx+closeIdx+1:]), endTag)
	if endIdx == -1 {
		return ""
	}
	inner := html[idx+closeIdx+1 : idx+closeIdx+1+endIdx]
	for {
		ti := strings.Index(inner, "<")
		if ti == -1 {
			break
		}
		tj := strings.Index(inner[ti:], ">")
		if tj == -1 {
			break
		}
		inner = inner[:ti] + inner[ti+tj+1:]
	}
	return strings.TrimSpace(inner)
}

func extractArticle(html string) string {
	for _, sel := range []string{"article", "main", `[role="main"]`, ".post-content", ".article-body", "#content"} {
		idx := strings.Index(strings.ToLower(html), "<"+sel)
		if idx == -1 {
			continue
		}
		end := strings.Index(strings.ToLower(html[idx:]), "</"+sel+">")
		if end == -1 {
			continue
		}
		return html[idx : idx+end+len("</"+sel+">")]
	}
	return html
}

// EscapeXML escapes special XML characters.
func EscapeXML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}

// Sanitize converts a string to a safe filename slug.
func Sanitize(s string) string {
	result := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		if r == ' ' {
			return '-'
		}
		return -1
	}, strings.ToLower(s))
	if len(result) > 50 {
		result = result[:50]
	}
	return strings.Trim(result, "-")
}
