package utils

import (
	"context"
	"io"

	"golang.org/x/time/rate"
)

// RateLimiter wraps a token-bucket rate limiter that can be shared
// across multiple readers (e.g., all connections for a single file).
// This ensures total throughput across all connections is capped.
type RateLimiter struct {
	limiter *rate.Limiter
}

// NewRateLimiter creates a shared rate limiter for the given bytes per second.
// If bytesPerSec <= 0, returns nil (meaning no limit).
func NewRateLimiter(bytesPerSec int64) *RateLimiter {
	if bytesPerSec <= 0 {
		return nil
	}

	// Burst size: allow up to 64KB bursts for smoother reads
	burst := int(bytesPerSec)
	if burst > 64*1024 {
		burst = 64 * 1024
	}
	if burst < 1 {
		burst = 1
	}

	return &RateLimiter{
		limiter: rate.NewLimiter(rate.Limit(bytesPerSec), burst),
	}
}

// WrapReader wraps an io.Reader with this shared rate limiter.
// If the RateLimiter is nil, returns the reader unwrapped.
func (rl *RateLimiter) WrapReader(r io.Reader) io.Reader {
	if rl == nil {
		return r
	}
	return &LimitedReader{
		reader:  r,
		limiter: rl.limiter,
		ctx:     context.Background(),
	}
}

// LimitedReader wraps an io.Reader with a token-bucket rate limiter.
// Multiple LimitedReaders can share the same underlying limiter to
// enforce a combined throughput cap across all of them.
type LimitedReader struct {
	reader  io.Reader
	limiter *rate.Limiter
	ctx     context.Context
}

// Read implements io.Reader with rate limiting.
func (lr *LimitedReader) Read(p []byte) (int, error) {
	// Limit the read size to the burst size to avoid waiting too long
	maxRead := lr.limiter.Burst()
	if len(p) > maxRead {
		p = p[:maxRead]
	}

	n, err := lr.reader.Read(p)
	if n > 0 {
		// Wait for tokens for the bytes we just read
		if waitErr := lr.limiter.WaitN(lr.ctx, n); waitErr != nil {
			return n, waitErr
		}
	}

	return n, err
}
