// Package httpx provides a shared HTTP client for ink's network calls.
//
// All outbound requests (webpage fetch, Gutenberg search/download, firmware
// checks) should go through this package instead of calling http.Get
// directly. A bare http.Get uses http.DefaultClient, which has no timeout —
// a slow or hanging server on the other end will block the CLI forever with
// no way out except Ctrl+C. Routing everything through one client also gives
// us one place to set a sane User-Agent and, later, things like retries or
// a --timeout flag.
package httpx

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// DefaultTimeout bounds how long any single request may take, including
// connection setup, redirects, and reading headers. Callers that stream a
// large body (e.g. firmware .bin downloads) still read resp.Body after this
// deadline applies to the initial round trip; use DownloadTimeout for those.
const DefaultTimeout = 20 * time.Second

// DownloadTimeout is used for requests expected to transfer larger files
// (ebooks, firmware images), where 20s to fully complete would be too tight.
const DownloadTimeout = 5 * time.Minute

// userAgent is sent on every request. Some sites (and Amazon's firmware
// pages) reject requests with no/unusual User-Agent headers.
const userAgent = "ink-cli/1.0 (+https://github.com/gamepunk/ink-cli)"

// Client is a shared client for short-lived requests (page fetch, search).
var Client = &http.Client{
	Timeout: DefaultTimeout,
}

// DownloadClient is a shared client for larger file transfers.
var DownloadClient = &http.Client{
	Timeout: DownloadTimeout,
}

// Get performs a GET request with the shared client, default timeout, and
// standard User-Agent header. It is a drop-in replacement for http.Get.
func Get(url string) (*http.Response, error) {
	return get(context.Background(), Client, url)
}

// GetForDownload is like Get but uses the longer DownloadTimeout, intended
// for requests whose response body is a large file being streamed to disk.
func GetForDownload(url string) (*http.Response, error) {
	return get(context.Background(), DownloadClient, url)
}

func get(ctx context.Context, client *http.Client, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("building request for %s: %w", url, err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("requesting %s: %w", url, err)
	}
	return resp, nil
}
