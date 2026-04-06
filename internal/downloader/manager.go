package downloader

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/Mark-0731/homebrew-dldfs/internal/utils"

	"github.com/vbauerster/mpb/v8"
)

// Config holds all download configuration from CLI flags.
type Config struct {
	MaxConn      int
	SpeedLimit   int64 // bytes per second per file, 0 = unlimited
	OutputDir    string
	Resume       bool
	MaxFiles     int
	Retries      int
	UseDirectIO  bool // Use WriteAt instead of part files
	AdaptiveMode bool // Dynamically adjust chunk count
}

// Manager orchestrates downloading multiple files concurrently.
type Manager struct {
	cfg      Config
	progress *mpb.Progress
	ctx      context.Context
	cancel   context.CancelFunc
	metaMu   sync.Mutex // protects metadata writes during shutdown
}

// NewManager creates a new download manager with the given config.
func NewManager(cfg Config) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	return &Manager{
		cfg:    cfg,
		ctx:    ctx,
		cancel: cancel,
	}
}

// Run downloads all URLs concurrently within the configured limits.
func (m *Manager) Run(urls []string) error {
	// Setup signal handling for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Fprintf(os.Stderr, "\n⚠  Interrupted! Saving progress for resume…\n")
		m.cancel()
	}()

	m.progress = NewProgressContainer()

	// Semaphore to limit concurrent file downloads
	sem := make(chan struct{}, m.cfg.MaxFiles)

	var wg sync.WaitGroup
	var errsMu sync.Mutex
	var errs []error

	for _, rawURL := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()

			// Acquire semaphore slot
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-m.ctx.Done():
				return
			}

			if err := m.downloadFile(url); err != nil {
				if m.ctx.Err() == nil {
					// Only report errors that aren't from cancellation
					errsMu.Lock()
					errs = append(errs, fmt.Errorf("%s: %w", url, err))
					errsMu.Unlock()
				}
			}
		}(rawURL)
	}

	wg.Wait()
	m.progress.Wait()

	if len(errs) > 0 {
		fmt.Fprintf(os.Stderr, "\n✗ %d download(s) failed:\n", len(errs))
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "  • %s\n", e)
		}
		return fmt.Errorf("%d download(s) failed", len(errs))
	}

	if m.ctx.Err() != nil {
		fmt.Fprintf(os.Stderr, "\n⏸  Downloads paused. Re-run with --resume to continue.\n")
		return nil
	}

	fmt.Fprintf(os.Stderr, "\n✓ All downloads completed successfully!\n")
	return nil
}

// downloadFile handles downloading a single URL with chunking, retries, and resume.
func (m *Manager) downloadFile(rawURL string) error {
	filename := utils.SanitizeFilename(rawURL)
	filePath := filepath.Join(m.cfg.OutputDir, filename)

	// Check for existing metadata (resume)
	var meta *DownloadMeta
	if m.cfg.Resume {
		existing, err := LoadMeta(m.cfg.OutputDir, filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "⚠  Could not load metadata for %s: %v\n", filename, err)
		}
		meta = existing
	}

	// Probe URL for file info (HEAD first, GET fallback on 403/error)
	probeCtx, probeCancel := context.WithTimeout(m.ctx, 30*time.Second)
	defer probeCancel()

	totalSize, rangeSupported, err := GetFileInfo(probeCtx, rawURL)
	if err != nil {
		return fmt.Errorf("file probe failed: %w", err)
	}

	// Update or create metadata
	if meta == nil {
		chunkCount := 1
		if rangeSupported {
			// Dynamic chunk count based on file size or user config
			if m.cfg.MaxConn > 0 {
				chunkCount = m.cfg.MaxConn
			} else {
				chunkCount = calculateChunkCount(totalSize)
			}
		}
		meta = &DownloadMeta{
			URL:             rawURL,
			Filename:        filename,
			TotalSize:       totalSize,
			ChunkCount:      chunkCount,
			ChunksCompleted: make([]bool, chunkCount),
			RangeSupported:  rangeSupported,
		}
	}

	// Add progress bar
	barTotal := totalSize
	if barTotal <= 0 {
		barTotal = 0 // unknown size
	}
	bar := AddFileBar(m.progress, filename, barTotal)

	// Create a single shared rate limiter for this file — all connections share it
	fileLimiter := utils.NewRateLimiter(m.cfg.SpeedLimit)

	if !meta.RangeSupported {
		// Single-stream download (no Range support)
		fmt.Fprintf(os.Stderr, "ℹ  %s: server doesn't support Range, using single connection\n", filename)
		err := DownloadSingleStream(m.ctx, rawURL, m.cfg.OutputDir, filename, fileLimiter, bar)
		if err != nil {
			bar.Abort(true)
			return err
		}
		bar.SetTotal(bar.Current(), true)
		DeleteMeta(m.cfg.OutputDir, filename)
		return nil
	}

	// Use direct WriteAt mode if enabled and file size is known
	if m.cfg.UseDirectIO && totalSize > 0 {
		return m.downloadFileDirect(rawURL, filename, filePath, meta, bar, fileLimiter)
	}

	// Traditional part-file mode
	return m.downloadFilePartMode(rawURL, filename, meta, bar, fileLimiter)
}

// downloadFileDirect uses WriteAt to write chunks directly to the final file.
func (m *Manager) downloadFileDirect(rawURL, filename, filePath string, meta *DownloadMeta, bar *mpb.Bar, fileLimiter *utils.RateLimiter) error {
	// Check if file already exists and is complete
	if info, err := os.Stat(filePath); err == nil && info.Size() == meta.TotalSize {
		fmt.Fprintf(os.Stderr, "✓ %s: already complete\n", filename)
		bar.SetTotal(meta.TotalSize, true)
		DeleteMeta(m.cfg.OutputDir, filename)
		return nil
	}

	// Create or open file
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		bar.Abort(true)
		return fmt.Errorf("create file: %w", err)
	}
	defer file.Close()

	// Preallocate file space
	if err := file.Truncate(meta.TotalSize); err != nil {
		bar.Abort(true)
		return fmt.Errorf("preallocate file: %w", err)
	}

	// Calculate chunks
	chunks := splitIntoChunks(meta.TotalSize, meta.ChunkCount)

	// Save initial metadata
	m.metaMu.Lock()
	if err := SaveMeta(m.cfg.OutputDir, meta); err != nil {
		m.metaMu.Unlock()
		bar.Abort(true)
		return fmt.Errorf("save metadata: %w", err)
	}
	m.metaMu.Unlock()

	// Download chunks concurrently with direct WriteAt
	var chunkWg sync.WaitGroup
	var progressMu sync.Mutex
	chunkErrs := make([]error, meta.ChunkCount)

	for i, chunk := range chunks {
		if meta.ChunksCompleted[i] {
			// Already completed from a previous run — update bar
			chunkSize := chunk.End - chunk.Start + 1
			bar.IncrBy(int(chunkSize))
			continue
		}

		chunkWg.Add(1)
		go func(idx int, c ChunkInfo) {
			defer chunkWg.Done()

			var lastErr error
			for attempt := 0; attempt <= m.cfg.Retries; attempt++ {
				if m.ctx.Err() != nil {
					chunkErrs[idx] = m.ctx.Err()
					return
				}

				if attempt > 0 {
					// Exponential backoff with jitter
					baseWait := time.Duration(attempt*attempt) * 500 * time.Millisecond
					jitter := time.Duration(rand.Int63n(int64(baseWait / 2)))
					wait := baseWait + jitter

					select {
					case <-time.After(wait):
					case <-m.ctx.Done():
						chunkErrs[idx] = m.ctx.Err()
						return
					}
				}

				err := DownloadChunkDirect(m.ctx, rawURL, c, file, fileLimiter, bar, &progressMu)
				if err == nil {
					// Mark chunk complete
					m.metaMu.Lock()
					meta.ChunksCompleted[idx] = true
					_ = SaveMeta(m.cfg.OutputDir, meta)
					m.metaMu.Unlock()
					return
				}
				lastErr = err
			}
			chunkErrs[idx] = fmt.Errorf("chunk %d failed after %d retries: %w", idx, m.cfg.Retries, lastErr)
		}(i, chunk)
	}

	chunkWg.Wait()

	// Check for chunk errors
	for _, e := range chunkErrs {
		if e != nil {
			bar.Abort(true)
			return e
		}
	}

	// All chunks complete
	bar.SetTotal(bar.Current(), true)
	DeleteMeta(m.cfg.OutputDir, filename)
	return nil
}

// downloadFilePartMode uses traditional .part file merging.
func (m *Manager) downloadFilePartMode(rawURL, filename string, meta *DownloadMeta, bar *mpb.Bar, fileLimiter *utils.RateLimiter) error {
	// Calculate chunks
	chunks := splitIntoChunks(meta.TotalSize, meta.ChunkCount)

	// Save initial metadata
	m.metaMu.Lock()
	if err := SaveMeta(m.cfg.OutputDir, meta); err != nil {
		m.metaMu.Unlock()
		bar.Abort(true)
		return fmt.Errorf("save metadata: %w", err)
	}
	m.metaMu.Unlock()

	// Download chunks concurrently
	var chunkWg sync.WaitGroup
	chunkErrs := make([]error, meta.ChunkCount)

	for i, chunk := range chunks {
		if meta.ChunksCompleted[i] {
			// Already completed from a previous run — update bar
			chunkSize := chunk.End - chunk.Start + 1
			bar.IncrBy(int(chunkSize))
			continue
		}

		chunkWg.Add(1)
		go func(idx int, c ChunkInfo) {
			defer chunkWg.Done()

			var lastErr error
			for attempt := 0; attempt <= m.cfg.Retries; attempt++ {
				if m.ctx.Err() != nil {
					chunkErrs[idx] = m.ctx.Err()
					return
				}

				if attempt > 0 {
					// Exponential backoff with jitter
					baseWait := time.Duration(attempt*attempt) * 500 * time.Millisecond
					jitter := time.Duration(rand.Int63n(int64(baseWait / 2)))
					wait := baseWait + jitter

					select {
					case <-time.After(wait):
					case <-m.ctx.Done():
						chunkErrs[idx] = m.ctx.Err()
						return
					}
				}

				err := DownloadChunk(m.ctx, rawURL, c, m.cfg.OutputDir, filename, fileLimiter, bar)
				if err == nil {
					// Mark chunk complete
					m.metaMu.Lock()
					meta.ChunksCompleted[idx] = true
					_ = SaveMeta(m.cfg.OutputDir, meta)
					m.metaMu.Unlock()
					return
				}
				lastErr = err
			}
			chunkErrs[idx] = fmt.Errorf("chunk %d failed after %d retries: %w", idx, m.cfg.Retries, lastErr)
		}(i, chunk)
	}

	chunkWg.Wait()

	// Check for chunk errors
	for _, e := range chunkErrs {
		if e != nil {
			bar.Abort(true)
			return e
		}
	}

	// All chunks complete — merge
	if err := MergeChunks(m.cfg.OutputDir, filename, meta.ChunkCount, meta.TotalSize); err != nil {
		bar.Abort(true)
		return fmt.Errorf("merge failed: %w", err)
	}

	bar.SetTotal(bar.Current(), true)
	DeleteMeta(m.cfg.OutputDir, filename)
	return nil
}

// calculateChunkCount determines optimal chunk count based on file size.
// <10MB → 4 connections
// <100MB → 8 connections
// >=100MB → 16 connections
func calculateChunkCount(totalSize int64) int {
	const (
		MB10  = 10 * 1024 * 1024
		MB100 = 100 * 1024 * 1024
	)

	if totalSize < MB10 {
		return 4
	} else if totalSize < MB100 {
		return 8
	}
	return 16
}

// splitIntoChunks divides totalSize bytes into n roughly-equal chunks.
func splitIntoChunks(totalSize int64, n int) []ChunkInfo {
	if n <= 0 {
		n = 1
	}

	chunkSize := totalSize / int64(n)
	chunks := make([]ChunkInfo, n)

	for i := 0; i < n; i++ {
		start := int64(i) * chunkSize
		end := start + chunkSize - 1
		if i == n-1 {
			end = totalSize - 1 // last chunk gets remainder
		}
		chunks[i] = ChunkInfo{
			Index: i,
			Start: start,
			End:   end,
		}
	}

	return chunks
}
