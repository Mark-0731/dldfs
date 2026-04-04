package downloader

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// MergeChunks merges all part files into the final output file.
// It reads .part0, .part1, ... .partN sequentially and writes to the final file.
// On success, it deletes all part files and the metadata file.
func MergeChunks(outputDir, filename string, chunkCount int, expectedSize int64) error {
	finalPath := filepath.Join(outputDir, filename)

	outFile, err := os.Create(finalPath)
	if err != nil {
		return fmt.Errorf("create final file: %w", err)
	}
	defer outFile.Close()

	var totalWritten int64

	for i := 0; i < chunkCount; i++ {
		partPath := partFilePath(outputDir, filename, i)

		partFile, err := os.Open(partPath)
		if err != nil {
			return fmt.Errorf("open part %d: %w", i, err)
		}

		n, err := io.Copy(outFile, partFile)
		partFile.Close()
		if err != nil {
			return fmt.Errorf("copy part %d: %w", i, err)
		}

		totalWritten += n
	}

	// Validate size
	if expectedSize > 0 && totalWritten != expectedSize {
		return fmt.Errorf("size mismatch: expected %d bytes, got %d bytes", expectedSize, totalWritten)
	}

	// Clean up part files
	for i := 0; i < chunkCount; i++ {
		os.Remove(partFilePath(outputDir, filename, i))
	}

	// Clean up metadata file
	DeleteMeta(outputDir, filename)

	return nil
}
