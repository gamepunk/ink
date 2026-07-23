package gutenberg

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// BookResult holds a search result from Project Gutenberg.
type BookResult struct {
	ID    int
	Title string
}

// DownloadByID downloads an ebook from Project Gutenberg by its ID.
func DownloadByID(id int) (string, int64, error) {
	epubURL := fmt.Sprintf("https://www.gutenberg.org/ebooks/%d.epub.images", id)
	noImgURL := fmt.Sprintf("https://www.gutenberg.org/ebooks/%d.epub.noimages", id)

	resp, err := http.Get(epubURL)
	if err != nil || resp.StatusCode != 200 {
		if resp != nil {
			resp.Body.Close()
		}
		resp, err = http.Get(noImgURL)
	}
	if err != nil {
		return "", 0, fmt.Errorf("download error: %w", err)
	}
	if resp.StatusCode != 200 {
		return "", 0, fmt.Errorf("ebook #%d not found", id)
	}
	defer resp.Body.Close()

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

// Search searches Project Gutenberg for books matching a query.
func Search(query string) ([]BookResult, error) {
	searchURL := fmt.Sprintf("https://gutendex.com/books/?%s", url.QueryEscape("search")+"="+url.QueryEscape(query))
	resp, err := http.Get(searchURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	body := string(data)

	var results []BookResult
	for {
		idx := strings.Index(body, "\"id\":")
		if idx == -1 {
			break
		}
		idEnd := strings.IndexAny(body[idx+5:], ",}\n")
		if idEnd == -1 {
			break
		}
		idStr := strings.TrimSpace(body[idx+5 : idx+5+idEnd])
		id, _ := strconv.Atoi(idStr)

		titleIdx := strings.Index(body[idx:], "\"title\":\"")
		title := ""
		if titleIdx != -1 {
			titleStart := idx + titleIdx + 9
			titleEnd := strings.Index(body[titleStart:], "\"")
			if titleEnd != -1 {
				title = body[titleStart : titleStart+titleEnd]
			}
		}

		if id > 0 {
			results = append(results, BookResult{ID: id, Title: title})
		}
		body = body[idx+5:]
		if len(results) >= 10 {
			break
		}
	}

	if len(results) == 0 {
		results, err = searchFallback(query)
	}

	return results, err
}

func searchFallback(query string) ([]BookResult, error) {
	searchURL := fmt.Sprintf("https://www.gutenberg.org/ebooks/search/?%s&submit_search=Go%%21", url.QueryEscape("query")+"="+url.QueryEscape(query))
	resp, err := http.Get(searchURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	body := string(data)

	var results []BookResult
	for {
		liIdx := strings.Index(body, "<li class=\"booklink\">")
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
