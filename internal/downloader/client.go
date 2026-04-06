package downloader

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"time"
)

// WARNING: InsecureHTTPClient skips TLS certificate verification.
// This is UNSAFE for production use — it makes connections vulnerable to
// man-in-the-middle attacks. Use ONLY for testing or when downloading from
// servers with expired/self-signed certificates that you explicitly trust.
var InsecureHTTPClient = &http.Client{
	Transport: &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // nolint:gosec — intentional for user-facing download tool
		},
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
			DualStack: true, // Enable IPv4 and IPv6
		}).DialContext,
		MaxIdleConns:          500,
		MaxIdleConnsPerHost:   100,
		MaxConnsPerHost:       0, // unlimited
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		ForceAttemptHTTP2:     true, // Enable HTTP/2
		DisableCompression:    false,
	},
	Timeout: 0, // No timeout for downloads
}

// SetBrowserHeaders adds browser-like headers to a request to avoid 403 blocks.
func SetBrowserHeaders(req *http.Request) {
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Connection", "keep-alive")
}

// GetFileInfo probes a URL to get Content-Length and Range support.
// Strategy:
//  1. Try HEAD request
//  2. If HEAD fails or returns 403 → fallback to GET with Range: bytes=0-0
//
// Returns the response (caller must close body) and any error.
func GetFileInfo(ctx context.Context, rawURL string) (contentLength int64, rangeSupported bool, err error) {
	// --- Attempt 1: HEAD request ---
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, rawURL, nil)
	if err != nil {
		return 0, false, fmt.Errorf("create HEAD request: %w", err)
	}
	SetBrowserHeaders(req)

	resp, err := InsecureHTTPClient.Do(req)
	if err == nil {
		resp.Body.Close()
		if resp.StatusCode < 400 {
			cl := resp.ContentLength
			rs := resp.Header.Get("Accept-Ranges") == "bytes" && cl > 0
			return cl, rs, nil
		}
		// 403 or other client error — fall through to GET fallback
	}

	// --- Attempt 2: GET with Range: bytes=0-0 (minimal body) ---
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, false, fmt.Errorf("create GET probe request: %w", err)
	}
	SetBrowserHeaders(req)
	req.Header.Set("Range", "bytes=0-0")

	resp, err = InsecureHTTPClient.Do(req)
	if err != nil {
		return 0, false, fmt.Errorf("GET probe failed: %w", err)
	}
	resp.Body.Close()

	if resp.StatusCode >= 400 {
		return 0, false, fmt.Errorf("server returned %d", resp.StatusCode)
	}

	// If server returned 206 Partial Content → Range is supported
	if resp.StatusCode == http.StatusPartialContent {
		// Content-Range: bytes 0-0/TOTAL
		cr := resp.Header.Get("Content-Range")
		var total int64
		if _, scanErr := fmt.Sscanf(cr, "bytes 0-0/%d", &total); scanErr == nil && total > 0 {
			return total, true, nil
		}
		// Couldn't parse Content-Range, but range IS supported
		return resp.ContentLength, true, nil
	}

	// Server returned 200 (ignored Range) — no range support
	return resp.ContentLength, false, nil
}
