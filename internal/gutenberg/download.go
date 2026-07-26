package gutenberg

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/gamepunk/ink-cli/internal/httpx"
)

// BookResult holds a search result from Project Gutenberg.
type BookResult struct {
	ID    int
	Title string
}

// searchResultLimit caps how many hits Search returns to the caller.
const searchResultLimit = 10

// DownloadByID downloads an ebook from Project Gutenberg by its ID.
func DownloadByID(id int) (string, int64, error) {
	epubURL := fmt.Sprintf("https://www.gutenberg.org/ebooks/%d.epub.images", id)
	noImgURL := fmt.Sprintf("https://www.gutenberg.org/ebooks/%d.epub.noimages", id)

	resp, err := httpx.GetForDownload(epubURL)
	if err != nil || resp.StatusCode != 200 {
		if resp != nil {
			resp.Body.Close()
		}
		resp, err = httpx.GetForDownload(noImgURL)
	}
	if err != nil {
		return "", 0, fmt.Errorf("download error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", 0, fmt.Errorf("ebook #%d not found", id)
	}

	filename := fmt.Sprintf("pg%d.epub", id)
	if cd := resp.Header.Get("Content-Disposition"); cd != "" {
		if i := strings.Index(cd, "filename="); i != -1 {
			filename = strings.Trim(cd[i+9:], "\"'; ")
		}
	}

	out, err := os.Create(filename)
	if err != nil {
		return "", 0, err
	}
	defer out.Close()

	n, err := io.Copy(out, resp.Body)
	if err != nil {
		return "", 0, err
	}
	return filename, n, nil
}

// gutendexResponse mirrors the relevant subset of gutendex.com's JSON API.
// Using a typed struct instead of scanning the raw body for `"id":` /
// `"title":"` markers means we get correctly-escaped strings (titles with
// embedded quotes, unicode, etc.) for free, and we stop silently producing
// garbage the moment the upstream API adds or reorders fields.
type gutendexResponse struct {
	Results []struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
	} `json:"results"`
}

// Search searches Project Gutenberg for books matching a query.
func Search(query string) ([]BookResult, error) {
	searchURL := "https://gutendex.com/books/?search=" + url.QueryEscape(query)
	resp, err := httpx.Get(searchURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("gutendex search failed (HTTP %d)", resp.StatusCode)
	}

	var parsed gutendexResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("parsing gutendex response: %w", err)
	}

	var results []BookResult
	for _, r := range parsed.Results {
		if r.ID <= 0 {
			continue
		}
		results = append(results, BookResult{ID: r.ID, Title: r.Title})
		if len(results) >= searchResultLimit {
			break
		}
	}

	if len(results) == 0 {
		return searchFallback(query)
	}
	return results, nil
}

// searchFallback scrapes the human-facing search page when the gutendex API
// is unreachable or returns no results. This path stays string-based since
// there's no JSON API to fall back on — gutenberg.org's search page is HTML.
// It's intentionally best-effort: any parsing miss just yields fewer results,
// never a crash.
func searchFallback(query string) ([]BookResult, error) {
	searchURL := "https://www.gutenberg.org/ebooks/search/?query=" + url.QueryEscape(query) + "&submit_search=Go%21"
	resp, err := httpx.Get(searchURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("gutenberg.org search failed (HTTP %d)", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	body := string(data)

	var results []BookResult
	for {
		liIdx := strings.Index(body, `<li class="booklink">`)
		if liIdx == -1 {
			break
		}
		linkIdx := strings.Index(body[liIdx:], "/ebooks/")
		if linkIdx == -1 {
			break
		}
		idStart := liIdx + linkIdx + 8
		idEnd := strings.IndexAny(body[idStart:], ".\"/")
		if idEnd == -1 {
			break
		}
		id, _ := strconv.Atoi(body[idStart : idStart+idEnd])
		if id > 0 {
			results = append(results, BookResult{ID: id, Title: query})
		}
		body = body[liIdx+20:]
		if len(results) >= searchResultLimit {
			break
		}
	}
	return results, nil
}

// FormatBytes returns a human-readable byte size.
func FormatBytes(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	if n < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
}
