package ebook

import (
	"archive/zip"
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
