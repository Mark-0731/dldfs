package utils

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"unicode"
)

// ParseSpeed converts a human-readable speed string to bytes per second.
// Supported formats: "1MB", "500KB", "2GB", "1.5MB", "100B"
// Case-insensitive. Returns 0 on invalid input.
func ParseSpeed(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}

	// Remove optional trailing "/s"
	s = strings.TrimSuffix(s, "/s")
	s = strings.TrimSpace(s)

	// Find where the numeric part ends and the unit begins
	i := 0
	for i < len(s) && (s[i] == '.' || (s[i] >= '0' && s[i] <= '9')) {
		i++
	}

	if i == 0 {
		return 0
	}

	numStr := s[:i]
	unit := strings.ToUpper(strings.TrimSpace(s[i:]))

	num, err := strconv.ParseFloat(numStr, 64)
	if err != nil || num <= 0 {
		return 0
	}

	var multiplier float64
	switch unit {
	case "B", "":
		multiplier = 1
	case "KB", "K":
		multiplier = 1024
	case "MB", "M":
		multiplier = 1024 * 1024
	case "GB", "G":
		multiplier = 1024 * 1024 * 1024
	default:
		return 0
	}

	return int64(num * multiplier)
}

// ParseURLsFromFile reads URLs from a text file, one per line.
// Blank lines and lines starting with # are skipped.
func ParseURLsFromFile(filePath string) ([]string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("cannot open URL file: %w", err)
	}
	defer f.Close()

	var urls []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading URL file: %w", err)
	}

	return urls, nil
}

// ValidateURL checks whether a string is a valid HTTP/HTTPS URL.
func ValidateURL(rawURL string) bool {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

// SanitizeFilename extracts a safe filename from a URL.
// Falls back to a sanitized version of the URL if no path basename exists.
func SanitizeFilename(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return sanitize(rawURL)
	}

	base := path.Base(u.Path)
	if base == "" || base == "." || base == "/" {
		// Use host + path as fallback
		base = u.Host + strings.ReplaceAll(u.Path, "/", "_")
	}

	return sanitize(base)
}

// sanitize removes unsafe characters from a filename.
func sanitize(name string) string {
	if name == "" {
		return "download"
	}

	var b strings.Builder
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}

	result := b.String()
	if result == "" {
		return "download"
	}

	// Trim leading dots/underscores
	result = strings.TrimLeft(result, "._")
	if result == "" {
		return "download"
	}

	return result
}
