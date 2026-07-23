package kindle

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseClippings(t *testing.T) {
	input := `The Great Gatsby (F. Scott Fitzgerald)
- Your Highlight on page 42 | Location 680-685 | Added on Monday, January 15, 2024 8:30:00 PM

So we beat on, boats against the current, borne back ceaselessly into the past.
==========
1984 (George Orwell)
- Your Highlight on page 87 | Location 1200-1205 | Added on Tuesday, February 20, 2024 7:15:00 PM

War is peace. Freedom is slavery. Ignorance is strength.
==========`

	tmp := filepath.Join(t.TempDir(), "clippings.txt")
	os.WriteFile(tmp, []byte(input), 0644)

	hs, err := ParseClippings(tmp)
	if err != nil {
		t.Fatalf("ParseClippings: %v", err)
	}
	if len(hs) != 2 {
		t.Fatalf("expected 2 highlights, got %d", len(hs))
	}
	if hs[0].Book != "The Great Gatsby" {
		t.Errorf("book = %q", hs[0].Book)
	}
	if hs[0].Location != "680-685" {
		t.Errorf("location = %q", hs[0].Location)
	}
}

func TestParseClippingsEdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		count int
	}{
		{"empty", "", 0},
		{"only separator", "==========", 0},
		{"no paren in title", "Some Book\n- Your Highlight on page 1 | Location 10-12 | Added on Monday\n\ntext\n==========", 0},
		{"multiple same book", `Book (Author)
- Your Highlight on page 1 | Location 10-12 | Added on Monday

First.
==========
Book (Author)
- Your Highlight on page 2 | Location 20-22 | Added on Tuesday

Second.
==========`, 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tmp := filepath.Join(t.TempDir(), "clip.txt")
			os.WriteFile(tmp, []byte(tc.input), 0644)
			hs, err := ParseClippings(tmp)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(hs) != tc.count {
				t.Errorf("got %d highlights, want %d", len(hs), tc.count)
			}
		})
	}
}

func TestGroupByBook(t *testing.T) {
	hs := []Highlight{
		{Book: "A", Author: "X", Text: "h1"},
		{Book: "A", Author: "X", Text: "h2"},
		{Book: "B", Author: "Y", Text: "h3"},
	}
	g := GroupByBook(hs)
	if len(g) != 2 {
		t.Fatalf("expected 2 groups, got %d", len(g))
	}
}

func TestExtractField(t *testing.T) {
	tests := []struct{ line, field, want string }{
		{"- Your Highlight on page 42 | Location 680-685", "page", "42"},
		{"- Your Highlight on page 126-127 | Location 2000", "page", "126-127"},
		{"- Your Highlight on Location 680-685 | Added on Monday", "location", "680-685"},
	}
	for _, tc := range tests {
		if got := extractField(tc.line, tc.field); got != tc.want {
			t.Errorf("extractField(%q, %q) = %q, want %q", tc.line, tc.field, got, tc.want)
		}
	}
}

func TestComputeStats(t *testing.T) {
	hs := []Highlight{
		{Book: "Gatsby", Author: "Fitz", Text: "hello world", Date: "Monday, January 15, 2024 8:30:00 PM"},
		{Book: "Gatsby", Author: "Fitz", Text: "foo bar baz", Date: "Monday, January 15, 2024 9:00:00 PM"},
		{Book: "1984", Author: "Orwell", Text: "big brother", Date: "Tuesday, February 20, 2024 7:15:00 PM"},
	}
	s := ComputeStats(hs)
	if s.Books != 2 {
		t.Errorf("Books = %d, want 2", s.Books)
	}
	if s.Highlights != 3 {
		t.Errorf("Highlights = %d, want 3", s.Highlights)
	}
	if s.Words != 7 {
		t.Errorf("Words = %d, want 7", s.Words)
	}
	if s.MonthsActive != 2 {
		t.Errorf("MonthsActive = %d, want 2", s.MonthsActive)
	}
	if len(s.TopBooks) != 2 {
		t.Errorf("TopBooks len = %d, want 2", len(s.TopBooks))
	}
	if s.TopBooks[0].Count != 2 {
		t.Errorf("top book count = %d, want 2", s.TopBooks[0].Count)
	}
}
