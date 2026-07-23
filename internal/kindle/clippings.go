package kindle

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// Highlight represents a single Kindle highlight/note.
type Highlight struct {
	Book, Author, Text, Page, Location, Date string
}

// ParseClippings reads a My Clippings.txt file and returns all highlights.
func ParseClippings(path string) ([]Highlight, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}
	entries := strings.Split(string(data), "==========")
	var hs []Highlight
	for _, e := range entries {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		lines := strings.Split(e, "\n")
		var clean []string
		for _, l := range lines {
			if l = strings.TrimSpace(l); l != "" {
				clean = append(clean, l)
			}
		}
		if len(clean) < 3 {
			continue
		}
		idx := strings.LastIndex(clean[0], "(")
		if idx == -1 || !strings.HasSuffix(clean[0], ")") {
			continue
		}
		hs = append(hs, Highlight{
			Book:     strings.TrimSpace(clean[0][:idx]),
			Author:   strings.TrimSpace(clean[0][idx+1 : len(clean[0])-1]),
			Text:     strings.Join(clean[2:], "\n"),
			Page:     extractField(clean[1], "page"),
			Location: extractField(clean[1], "location"),
			Date:     strings.TrimSpace(extractField(clean[1], "added")),
		})
	}
	return hs, nil
}

func extractField(line, field string) string {
	switch field {
	case "page":
		if i := strings.Index(strings.ToLower(line), "page "); i != -1 {
			r := line[i+5:]
			if j := strings.IndexAny(r, " |\t"); j != -1 {
				r = r[:j]
			}
			return strings.TrimSpace(r)
		}
	case "location":
		if i := strings.Index(strings.ToLower(line), "location "); i != -1 {
			r := line[i+9:]
			if j := strings.IndexAny(r, " |\t"); j != -1 {
				r = r[:j]
			}
			return strings.TrimSpace(r)
		}
	case "added":
		if i := strings.Index(strings.ToLower(line), "added on "); i != -1 {
			return line[i+9:]
		}
	}
	return ""
}

// GroupByBook groups highlights by book title and author.
func GroupByBook(hs []Highlight) map[string][]Highlight {
	m := make(map[string][]Highlight)
	for _, h := range hs {
		k := h.Book + "|" + h.Author
		m[k] = append(m[k], h)
	}
	return m
}

// Stats holds computed reading statistics.
type Stats struct {
	Books       int
	Highlights  int
	Words       int
	MonthsActive int
	TopBooks    []BookCount
	Months      map[string]int
}

// BookCount is a book name with highlight count.
type BookCount struct {
	Name  string
	Count int
}

// ComputeStats computes reading statistics from highlights.
func ComputeStats(hs []Highlight) Stats {
	books := make(map[string]int)
	months := make(map[string]int)
	totalWords := 0
	for _, h := range hs {
		books[h.Book]++
		totalWords += len(strings.Fields(h.Text))
		if h.Date != "" {
			if t, err := time.Parse("Monday, January 2, 2006 15:04:05 PM", h.Date); err == nil {
				months[t.Format("January 2006")]++
			}
		}
	}
	var top []BookCount
	for k, v := range books {
		top = append(top, BookCount{Name: k, Count: v})
	}
	sort.Slice(top, func(i, j int) bool { return top[i].Count > top[j].Count })
	return Stats{
		Books:        len(books),
		Highlights:   len(hs),
		Words:        totalWords,
		MonthsActive: len(months),
		TopBooks:     top,
		Months:       months,
	}
}
