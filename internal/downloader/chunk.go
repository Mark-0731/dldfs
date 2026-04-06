package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/Mark-0731/homebrew-dldfs/internal/utils"

	"github.com/vbauerster/mpb/v8"
)

// ChunkInfo describes a byte range chunk to download.
type ChunkInfo struct {
	Index int
	Start int64
	End   int64 // inclusive
}

// partFilePath returns the path to a chunk's temporary file.
func partFilePath(outputDir, filename string, index int) string {
	return filepath.Join(outputDir, fmt.Sprintf("%s.part%d", filename, index))
}

// DownloadChunkDirect downloads a chunk directly to the target file using WriteAt.
// This eliminates the need for merging and improves performance.
func DownloadChunkDirect(ctx context.Context, url string, chunk ChunkInfo, file *os.File, fileLimiter *utils.RateLimiter, bar *mpb.Bar, progressMu *sync.Mutex) error {
	// Build HTTP request with Range header
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	SetBrowserHeaders(req)
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", chunk.Start, chunk.End))

	resp, err := InsecureHTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	// Handle retryable HTTP status codes
	if resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode == http.StatusInternalServerError ||
		resp.StatusCode == http.StatusServiceUnavailable ||
		resp.StatusCode == http.StatusBadGateway {
		return fmt.Errorf("retryable status %d for chunk %d", resp.StatusCode, chunk.Index)
	}

	if resp.StatusCode != http.StatusPartialContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d for chunk %d", resp.StatusCode, chunk.Index)
	}

	// Wrap with shared file-level rate limiter
	var reader io.Reader = resp.Body
	if fileLimiter != nil {
		reader = fileLimiter.WrapReader(reader)
	}

	// Use larger buffer for better performance (256KB)
	buf := make([]byte, 256*1024)
	offset := chunk.Start

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		n, readErr := reader.Read(buf)
		if n > 0 {
			// Write directly to file at specific offset
			if _, writeErr := file.WriteAt(buf[:n], offset); writeErr != nil {
				return fmt.Errorf("write to file: %w", writeErr)
			}
			offset += int64(n)

			// Update progress bar (thread-safe)
			if bar != nil {
				progressMu.Lock()
				bar.IncrBy(n)
				progressMu.Unlock()
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			return fmt.Errorf("read response: %w", readErr)
		}
	}

	return nil
}

// DownloadChunk downloads a single byte-range chunk of a file.
// It writes to a temporary .partN file and reports progress to the bar.
// It supports resuming from a partially-downloaded part file.
// The fileLimiter is shared across all chunks of the same file to cap total speed.
func DownloadChunk(ctx context.Context, url string, chunk ChunkInfo, outputDir, filename string, fileLimiter *utils.RateLimiter, bar *mpb.Bar) error {
	partPath := partFilePath(outputDir, filename, chunk.Index)

	// Check existing part file for resume
	var existingSize int64
	if info, err := os.Stat(partPath); err == nil {
		existingSize = info.Size()
	}

	expectedSize := chunk.End - chunk.Start + 1

	// Already complete
	if existingSize == expectedSize {
		if bar != nil {
			bar.IncrBy(int(existingSize))
		}
		return nil
	}

	// If existing file is larger than expected, something is wrong — start over
	if existingSize > expectedSize {
		existingSize = 0
	}

	actualStart := chunk.Start + existingSize

	// Build HTTP request with Range header
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	SetBrowserHeaders(req)
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", actualStart, chunk.End))

	resp, err := InsecureHTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	// Handle retryable HTTP status codes
	if resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode == http.StatusInternalServerError ||
		resp.StatusCode == http.StatusServiceUnavailable ||
		resp.StatusCode == http.StatusBadGateway {
		return fmt.Errorf("retryable status %d for chunk %d", resp.StatusCode, chunk.Index)
	}

	if resp.StatusCode != http.StatusPartialContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d for chunk %d", resp.StatusCode, chunk.Index)
	}

	// Open file for writing (append if resuming)
	var f *os.File
	if existingSize > 0 {
		f, err = os.OpenFile(partPath, os.O_WRONLY|os.O_APPEND, 0o644)
		// Update bar for already-downloaded bytes
		if bar != nil {
			bar.IncrBy(int(existingSize))
		}
	} else {
		f, err = os.Create(partPath)
	}
	if err != nil {
		return fmt.Errorf("open part file: %w", err)
	}
	defer f.Close()

	// Wrap with shared file-level rate limiter
	var reader io.Reader = resp.Body
	if fileLimiter != nil {
		reader = fileLimiter.WrapReader(reader)
	}

	// Read and write with progress reporting (256KB buffer)
	buf := make([]byte, 256*1024)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		n, readErr := reader.Read(buf)
		if n > 0 {
			if _, writeErr := f.Write(buf[:n]); writeErr != nil {
				return fmt.Errorf("write to part file: %w", writeErr)
			}
			if bar != nil {
				bar.IncrBy(n)
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			return fmt.Errorf("read response: %w", readErr)
		}
	}

	return nil
}

// DownloadSingleStream downloads a file without chunking (when server doesn't support Range).
// The fileLimiter caps total download speed for this file.
func DownloadSingleStream(ctx context.Context, url, outputDir, filename string, fileLimiter *utils.RateLimiter, bar *mpb.Bar) error {
	filePath := filepath.Join(outputDir, filename)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	SetBrowserHeaders(req)

	resp, err := InsecureHTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	f, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	var reader io.Reader = resp.Body
	if fileLimiter != nil {
		reader = fileLimiter.WrapReader(reader)
	}

	buf := make([]byte, 256*1024) // 256KB buffer for optimal performance
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		n, readErr := reader.Read(buf)
		if n > 0 {
			if _, writeErr := f.Write(buf[:n]); writeErr != nil {
				return fmt.Errorf("write file: %w", writeErr)
			}
			if bar != nil {
				bar.IncrBy(n)
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			return fmt.Errorf("read response: %w", readErr)
		}
	}

	return nil
}
