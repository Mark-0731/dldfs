package downloader

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// DownloadMeta stores resume metadata for a download.
type DownloadMeta struct {
	URL             string `json:"url"`
	Filename        string `json:"filename"`
	TotalSize       int64  `json:"total_size"`
	ChunkCount      int    `json:"chunk_count"`
	ChunksCompleted []bool `json:"chunks_completed"`
	RangeSupported  bool   `json:"range_supported"`
}

// metaPath returns the path to the metadata file for a given filename.
func metaPath(outputDir, filename string) string {
	return filepath.Join(outputDir, filename+".dldfs.json")
}

// SaveMeta writes metadata to disk.
func SaveMeta(outputDir string, meta *DownloadMeta) error {
	path := metaPath(outputDir, meta.Filename)
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write metadata: %w", err)
	}
	return nil
}

// LoadMeta reads metadata from disk. Returns nil if no metadata exists.
func LoadMeta(outputDir, filename string) (*DownloadMeta, error) {
	path := metaPath(outputDir, filename)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read metadata: %w", err)
	}

	var meta DownloadMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return nil, fmt.Errorf("unmarshal metadata: %w", err)
	}
	return &meta, nil
}

// DeleteMeta removes the metadata file.
func DeleteMeta(outputDir, filename string) {
	os.Remove(metaPath(outputDir, filename))
}
