package ebook

import (
	"archive/zip"
	"fmt"
	"html"
	"io"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/gamepunk/ink-cli/internal/httpx"
)

// FetchResult holds the result of a webpage fetch.
type FetchResult struct {
	Title   string
	Content string // raw extracted HTML fragment; rendered into paragraphs by BuildEPUB
	Domain  string
}

// FetchWebpage downloads a webpage and extracts article content.
func FetchWebpage(targetURL string) (*FetchResult, error) {
	resp, err := httpx.Get(targetURL)
	if err != nil {
		return nil, fmt.Errorf("fetch error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("fetch error: HTTP %d for %s", resp.StatusCode, targetURL)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	pageHTML := string(body)

	title := extractTag(pageHTML, "title")
	if title == "" {
		title = extractTag(pageHTML, "h1")
	}
	if title == "" {
		title = "Saved Article"
	}

	content := extractArticle(pageHTML)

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

	// result.Content is a raw HTML fragment scraped from an arbitrary web
	// page, so it's neither guaranteed to be well-formed XML nor safe to
	// XML-escape wholesale (that would just show literal "<p>" tags to the
	// reader instead of rendered paragraphs). Instead we reduce it to plain
	// paragraphs and rebuild clean, valid XHTML around them: each paragraph
	// is escaped individually and wrapped in its own <p>, which is well-
	// formed regardless of how messy the source markup was.
	paragraphs := htmlToParagraphs(result.Content)
	var bodyHTML strings.Builder
	if len(paragraphs) == 0 {
		bodyHTML.WriteString("<p>(no readable content could be extracted from this page)</p>")
	} else {
		for _, p := range paragraphs {
			bodyHTML.WriteString("<p>")
			bodyHTML.WriteString(EscapeXML(p))
			bodyHTML.WriteString("</p>\n")
		}
	}

	articleHTML := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<!DOCTYPE html><html xmlns="http://www.w3.org/1999/xhtml"><head><title>%s</title></head><body>%s</body></html>`, titleEscaped, bodyHTML.String())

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

// extractTag returns the text content of the first <tag>...</tag> match,
// with any nested markup stripped and HTML entities decoded. The `(\s|>)`
// boundary after the tag name matters: without it, "<title" would also
// match the start of a hypothetical "<titlebar>" tag.
func extractTag(pageHTML, tag string) string {
	re := regexp.MustCompile(`(?is)<` + tag + `(\s[^>]*)?>(.*?)</` + tag + `\s*>`)
	m := re.FindStringSubmatch(pageHTML)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(html.UnescapeString(stripTags(m[2])))
}

var (
	scriptStyleRe = regexp.MustCompile(`(?is)<(script|style)\b[^>]*>.*?</(?:script|style)\s*>`)
	commentRe     = regexp.MustCompile(`(?s)<!--.*?-->`)
	openTagRe     = regexp.MustCompile(`<([a-zA-Z][a-zA-Z0-9]*)([^>]*)>`)
	blockBreakRe  = regexp.MustCompile(`(?i)</?(?:p|div|br|li|h[1-6]|blockquote|section|article|tr)\b[^>]*/?>`)
	tagRe         = regexp.MustCompile(`<[^>]*>`)
	spaceRunRe    = regexp.MustCompile(`[ \t\r\f\v]+`)
)

// contentSelector describes one candidate container for the main article
// text. Selectors are tried in order; the first that matches wins.
type contentSelector struct {
	tagName string         // exact tag name to match (e.g. "article"), or "" to match any tag
	attrRe  *regexp.Regexp // if set, the tag's attribute string must match this
}

// extractArticle returns the raw HTML fragment of the page's main content
// container, trying a few common conventions before falling back to the
// whole page. Unlike a plain substring search, this matches selectors like
// ".post-content" or "#content" against actual tag attributes rather than
// literally searching for the CSS-selector syntax as HTML text (which never
// occurs in real markup and previously made those selectors permanently
// dead code).
func extractArticle(pageHTML string) string {
	cleaned := commentRe.ReplaceAllString(pageHTML, "")

	selectors := []contentSelector{
		{tagName: "article"},
		{tagName: "main"},
		{attrRe: regexp.MustCompile(`(?i)\brole\s*=\s*["']main["']`)},
		{attrRe: regexp.MustCompile(`(?i)\bclass\s*=\s*["'][^"']*\bpost-content\b`)},
		{attrRe: regexp.MustCompile(`(?i)\bclass\s*=\s*["'][^"']*\barticle-body\b`)},
		{attrRe: regexp.MustCompile(`(?i)\bid\s*=\s*["']content["']`)},
	}

	for _, sel := range selectors {
		if fragment, ok := findElement(cleaned, sel); ok {
			return fragment
		}
	}
	return cleaned
}

// findElement scans pageHTML for an opening tag matching sel and, if found,
// returns the full element (open tag through its matching close tag).
func findElement(pageHTML string, sel contentSelector) (string, bool) {
	for _, m := range openTagRe.FindAllStringSubmatchIndex(pageHTML, -1) {
		tagName := strings.ToLower(pageHTML[m[2]:m[3]])
		attrs := pageHTML[m[4]:m[5]]

		if sel.tagName != "" && tagName != sel.tagName {
			continue
		}
		if sel.attrRe != nil && !sel.attrRe.MatchString(attrs) {
			continue
		}
		// A self-closing tag (rare for content containers, but cheap to
		// guard against) has no body to extract.
		if strings.HasSuffix(strings.TrimSpace(attrs), "/") {
			continue
		}

		start := m[0]
		end, ok := findMatchingClose(pageHTML, m[1], tagName)
		if !ok {
			continue
		}
		return pageHTML[start:end], true
	}
	return "", false
}

// findMatchingClose scans forward from pos, tracking nested open/close tags
// of tagName, and returns the index just past the matching closing tag.
// This handles a container that contains further nested instances of the
// same tag (e.g. an <article> wrapping another <article>), which a naive
// "find the next </tag>" search would get wrong.
func findMatchingClose(pageHTML string, pos int, tagName string) (int, bool) {
	openRe := regexp.MustCompile(`(?i)<` + tagName + `(\s[^>]*)?>`)
	closeRe := regexp.MustCompile(`(?i)</` + tagName + `\s*>`)

	depth := 1
	for {
		rest := pageHTML[pos:]
		closeLoc := closeRe.FindStringIndex(rest)
		if closeLoc == nil {
			return 0, false
		}
		openLoc := openRe.FindStringIndex(rest)
		if openLoc != nil && openLoc[0] < closeLoc[0] {
			depth++
			pos += openLoc[1]
			continue
		}
		depth--
		pos += closeLoc[1]
		if depth == 0 {
			return pos, true
		}
	}
}

// htmlToParagraphs reduces an HTML fragment to a slice of plain-text
// paragraphs: script/style/comments are dropped, block-level element
// boundaries become paragraph breaks, remaining tags are stripped, and
// entities are decoded. Used to turn arbitrary scraped markup into safe,
// well-formed XHTML content (see BuildEPUB).
func htmlToParagraphs(fragment string) []string {
	cleaned := scriptStyleRe.ReplaceAllString(fragment, "")
	cleaned = commentRe.ReplaceAllString(cleaned, "")
	cleaned = blockBreakRe.ReplaceAllString(cleaned, "\n")
	cleaned = tagRe.ReplaceAllString(cleaned, "")
	cleaned = html.UnescapeString(cleaned)

	var paragraphs []string
	for _, line := range strings.Split(cleaned, "\n") {
		line = strings.TrimSpace(spaceRunRe.ReplaceAllString(line, " "))
		if line != "" {
			paragraphs = append(paragraphs, line)
		}
	}
	return paragraphs
}

// stripTags removes all "<...>" markup, keeping only text content.
func stripTags(s string) string {
	return tagRe.ReplaceAllString(s, "")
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
