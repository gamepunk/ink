package ebook

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddKoboSpan(t *testing.T) {
	tests := []struct {
		name, in, contains string
	}{
		{"basic", "<body><p>Hello.</p></body>", `<span class="koboSpan"`},
		{"meta", "<body><p>Test</p></body>", `<meta name="Kobo.KoboSpan"`},
		{"end span", "<body><p>X</p></body>", "</span></p>"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := AddKoboSpan(tc.in)
			if !strings.Contains(out, tc.contains) {
				t.Errorf("AddKoboSpan = %s, want to contain %s", out, tc.contains)
			}
		})
	}
}

func TestCBZ2Epub(t *testing.T) {
	dir := t.TempDir()

	cbzPath := filepath.Join(dir, "comic.cbz")
	cbzFile, _ := os.Create(cbzPath)
	zw := zip.NewWriter(cbzFile)
	w1, _ := zw.Create("page1.jpg")
	w1.Write([]byte{0xFF, 0xD8, 0xFF})
	w2, _ := zw.Create("page2.png")
	w2.Write([]byte{0x89, 0x50, 0x4E, 0x47})
	zw.Close()
	cbzFile.Close()

	epubPath := filepath.Join(dir, "out.epub")
	if err := CBZ2Epub(cbzPath, epubPath); err != nil {
		t.Fatalf("CBZ2Epub: %v", err)
	}

	r, err := zip.OpenReader(epubPath)
	if err != nil {
		t.Fatalf("not a valid ZIP: %v", err)
	}
	defer r.Close()

	names := make(map[string]bool)
	for _, f := range r.File {
		names[f.Name] = true
	}
	for _, req := range []string{"mimetype", "META-INF/container.xml", "content.opf", "toc.ncx"} {
		if !names[req] {
			t.Errorf("missing required entry %q", req)
		}
	}
}

func TestExtractCover(t *testing.T) {
	dir := t.TempDir()

	epubPath := filepath.Join(dir, "book.epub")
	epubFile, _ := os.Create(epubPath)
	zw := zip.NewWriter(epubFile)
	mw, _ := zw.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	mw.Write([]byte("application/epub+zip"))
	cw, _ := zw.Create("OEBPS/cover.jpg")
	cw.Write([]byte{0xFF, 0xD8, 0xFF, 0xE0})
	zw.Close()
	epubFile.Close()

	outPath := filepath.Join(dir, "extracted.jpg")
	if err := ExtractCover(epubPath, outPath); err != nil {
		t.Fatalf("ExtractCover: %v", err)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("cannot read extracted: %v", err)
	}
	if len(data) != 4 {
		t.Errorf("data len = %d, want 4", len(data))
	}
}

func TestFindImages(t *testing.T) {
	tests := []struct {
		html string
		want int
	}{
		{`<img src="a.jpg">`, 1},
		{`<img src="a.jpg"><img src="b.png">`, 2},
		{`no images`, 0},
	}
	for _, tc := range tests {
		got := FindImages(tc.html)
		if len(got) != tc.want {
			t.Errorf("FindImages(%q) = %d, want %d", tc.html, len(got), tc.want)
		}
	}
}

func TestEscapeXML(t *testing.T) {
	if s := EscapeXML("<hello> & \"world\""); s != "&lt;hello&gt; &amp; &quot;world&quot;" {
		t.Errorf("EscapeXML = %q", s)
	}
}

func TestSanitize(t *testing.T) {
	if s := Sanitize("Pride and Prejudice"); s != "pride-and-prejudice" {
		t.Errorf("Sanitize = %q", s)
	}
}

func TestExtractTag(t *testing.T) {
	tests := []struct{ html, tag, want string }{
		{"<title>Hello</title>", "title", "Hello"},
		{"<h1>Title</h1>", "h1", "Title"},
		{"<p>no title</p>", "title", ""},
	}
	for _, tc := range tests {
		got := extractTag(tc.html, tc.tag)
		if got != tc.want {
			t.Errorf("extractTag(%q, %q) = %q, want %q", tc.html, tc.tag, got, tc.want)
		}
	}
}

func TestExtractArticleTagSelector(t *testing.T) {
	page := `<html><body><nav>menu</nav><article><p>Hello world.</p></article></body></html>`
	got := extractArticle(page)
	if !strings.Contains(got, "Hello world.") || strings.Contains(got, "menu") {
		t.Errorf("extractArticle picked the wrong container: %q", got)
	}
}

func TestExtractArticleClassSelector(t *testing.T) {
	// Regression test: previously the ".post-content" / "#content" /
	// "[role=\"main\"]" selectors were compared against the HTML text
	// literally (searching for the string "<.post-content"), which never
	// occurs in real markup, so those selectors were permanently dead
	// code. This checks they now match real attribute-based containers.
	page := `<html><body><header>nav stuff</header>` +
		`<div class="sidebar widget">ignore me</div>` +
		`<div class="post-content"><p>Real article text.</p></div>` +
		`</body></html>`
	got := extractArticle(page)
	if !strings.Contains(got, "Real article text.") {
		t.Errorf("extractArticle did not find .post-content container: %q", got)
	}
	if strings.Contains(got, "ignore me") {
		t.Errorf("extractArticle picked up unrelated sidebar content: %q", got)
	}
}

func TestExtractArticleFallsBackToWholePage(t *testing.T) {
	page := `<html><body><p>Just a plain page, no article/main wrapper.</p></body></html>`
	got := extractArticle(page)
	if !strings.Contains(got, "Just a plain page") {
		t.Errorf("extractArticle fallback should return the whole page, got: %q", got)
	}
}

func TestHTMLToParagraphs(t *testing.T) {
	fragment := `<article><script>alert(1)</script><p>Hello <b>world</b> &amp; friends.</p><p>Second paragraph.</p></article>`
	got := htmlToParagraphs(fragment)
	want := []string{"Hello world & friends.", "Second paragraph."}
	if len(got) != len(want) {
		t.Fatalf("htmlToParagraphs = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("paragraph %d = %q, want %q", i, got[i], want[i])
		}
	}
	for _, p := range got {
		if strings.Contains(p, "alert(1)") {
			t.Errorf("script content leaked into paragraphs: %q", p)
		}
	}
}

func TestBuildEPUBEscapesContentAsRenderedParagraphsNotLiteralTags(t *testing.T) {
	// Regression test for the double-escaping bug: BuildEPUB used to run
	// EscapeXML over the raw extracted HTML fragment, which turned every
	// "<p>" in the article into the literal text "&lt;p&gt;" visible to
	// the reader instead of an actual rendered paragraph.
	result := &FetchResult{
		Title:   "A & B",
		Content: `<article><p>Price: $5 &lt; $10, ok?</p></article>`,
		Domain:  "example.com",
	}

	dir := t.TempDir()
	outPath := filepath.Join(dir, "test.epub")
	if err := BuildEPUB(result, "https://example.com/a", outPath); err != nil {
		t.Fatalf("BuildEPUB: %v", err)
	}

	r, err := zip.OpenReader(outPath)
	if err != nil {
		t.Fatalf("opening generated epub: %v", err)
	}
	defer r.Close()

	var contentHTML string
	for _, f := range r.File {
		if f.Name == "content.html" {
			rc, err := f.Open()
			if err != nil {
				t.Fatalf("opening content.html: %v", err)
			}
			data, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				t.Fatalf("reading content.html: %v", err)
			}
			contentHTML = string(data)
		}
	}
	if contentHTML == "" {
		t.Fatal("content.html not found in generated epub")
	}

	if !strings.Contains(contentHTML, "<p>Price: $5 &lt; $10, ok?</p>") {
		t.Errorf("expected a rendered <p> paragraph with text escaped, got: %s", contentHTML)
	}
	if strings.Contains(contentHTML, "&lt;p&gt;") || strings.Contains(contentHTML, "&lt;article&gt;") {
		t.Errorf("content.html contains literal escaped tags (double-escaping bug): %s", contentHTML)
	}
	if !strings.Contains(contentHTML, "<title>A &amp; B</title>") {
		t.Errorf("expected escaped title, got: %s", contentHTML)
	}
}

func TestDetermineUnpackType(t *testing.T) {
	tests := []struct{ path, want string }{
		{"book.azw3", "azw3"},
		{"book.azw", "azw3"},
		{"book.mobi", "mobi"},
		{"book.kfx", "kfx"},
		{"book.epub", "unknown"},
	}
	for _, tc := range tests {
		if got := DetermineUnpackType(tc.path); got != tc.want {
			t.Errorf("DetermineUnpackType(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}
