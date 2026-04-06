# dldfs - Blazing Fast Multi-Connection Downloader

A high-performance CLI download manager with IDM-level speed and efficiency.

## Features

- **Multi-connection downloads**: Split files into 4-16 parallel chunks based on file size
- **HTTP/2 support**: Optimized transport with 500 max connections
- **Direct WriteAt mode**: No merge step needed, writes directly to final file
- **Smart resume**: Automatic resume from last byte with metadata tracking
- **Retry system**: Exponential backoff with jitter for failed chunks
- **Progress bars**: Real-time speed, ETA, and percentage display
- **Speed limiting**: Optional bandwidth control
- **Concurrent downloads**: Download multiple files simultaneously

## Installation

### Homebrew (macOS/Linux)

```bash
brew install Mark-0731/dldfs/dldfs
```

### From Source

```bash
go install github.com/Mark-0731/homebrew-dldfs@latest
```

## Usage

### Basic download
```bash
dldfs https://example.com/file.zip
```

### Multiple files
```bash
dldfs https://example.com/file1.zip https://example.com/file2.zip
```

### With options
```bash
# Custom output directory
dldfs --output-dir ~/Downloads https://example.com/file.zip

# Limit speed to 1MB/s
dldfs --speed 1MB https://example.com/file.zip

# Set max connections
dldfs --max-conn 16 https://example.com/file.zip

# Disable direct I/O (use part files)
dldfs --direct-io=false https://example.com/file.zip
```

### From URL file
```bash
# Create urls.txt with one URL per line
dldfs --file urls.txt
```

## Options

```
Flags:
  --max-conn int        Max connections per file (0 = auto: 4-16 based on file size)
  --speed string        Max speed limit (e.g. 1MB, 500KB). Empty = unlimited
  --file string         Path to text file containing URLs (one per line)
  --output-dir string   Directory to save downloads (default ".")
  --resume              Enable resume support (default true)
  --max-files int       Max simultaneous file downloads (default 3)
  --retries int         Max retries per chunk on failure (default 5)
  --direct-io           Use direct WriteAt (faster, no merge needed) (default true)
  --adaptive            Dynamically adjust chunk count based on speed
```

## Performance

- **Buffer size**: 256KB for optimal throughput
- **HTTP transport**: 500 max idle connections, 100 per host
- **Dynamic chunking**: 
  - Files < 10MB: 4 connections
  - Files < 100MB: 8 connections
  - Files ≥ 100MB: 16 connections
- **Direct file writing**: Eliminates merge overhead using WriteAt

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Author

Mark-0731
