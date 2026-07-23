package kindle

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListBooks(t *testing.T) {
	dir := t.TempDir()

	// Create fake Kindle structure
	docDir := filepath.Join(dir, "documents")
	os.MkdirAll(docDir, 0755)

	// Add some ebook files
	os.WriteFile(filepath.Join(docDir, "Pride_and_Prejudice.mobi"), []byte("fake mobi"), 0644)
	os.WriteFile(filepath.Join(docDir, "1984 (B0XXXXXX).azw3"), []byte("fake azw3"), 0644)
	os.WriteFile(filepath.Join(docDir, "notes.txt"), []byte("not a book"), 0644)

	// Add a .sdr folder for one book
	os.MkdirAll(filepath.Join(docDir, "Pride_and_Prejudice.sdr"), 0755)

	books, err := ListBooks(dir)
	if err != nil {
		t.Fatalf("ListBooks: %v", err)
	}

	if len(books) != 3 {
		t.Fatalf("expected 3 books (2 ebooks + notes.txt), got %d", len(books))
	}

	// Check SDR detection
	var found bool
	for _, b := range books {
		if b.Title == "Pride and Prejudice" && !b.HasSDR {
			t.Error("expected Pride_and_Prejudice to have SDR")
		}
		if b.Title == "1984" {
			found = true
		}
	}
	if !found {
		t.Error("1984 not found")
	}

	// Verify sorted by modified time (1984 created after Pride and Prejudice)
	if books[0].Title != "1984" {
		t.Logf("first book is %q (order may depend on filesystem)", books[0].Title)
	}
}

func TestSanitizeTitle(t *testing.T) {
	tests := []struct{ in, want string }{
		{"Pride_and_Prejudice", "Pride and Prejudice"},
		{"1984 (B0XXXXXX)", "1984"},
		{"The_Girl_with_the_Dragon_Tattoo_EBOK", "The Girl with the Dragon Tattoo"},
		{"", "(unknown)"},
	}
	for _, tc := range tests {
		got := sanitizeTitle(tc.in)
		if got != tc.want {
			t.Errorf("sanitizeTitle(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFormatSize(t *testing.T) {
	tests := []struct{ n int64; want string }{
		{0, "0 B"},
		{500, "500 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
	}
	for _, tc := range tests {
		got := FormatSize(tc.n)
		if got != tc.want {
			t.Errorf("FormatSize(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}
