package cmd

import (
	"fmt"
	"os"

	"github.com/Mark-0731/homebrew-dldfs/internal/downloader"
	"github.com/Mark-0731/homebrew-dldfs/internal/utils"

	"github.com/spf13/cobra"
)

var (
	maxConn      int
	speed        string
	urlFile      string
	outputDir    string
	resume       bool
	maxFiles     int
	retries      int
	useDirectIO  bool
	adaptiveMode bool
)

var rootCmd = &cobra.Command{
	Use:   "dldfs [flags] [urls...]",
	Short: "dldfs — a blazing-fast multi-connection CLI downloader",
	Long: `dldfs is a terminal-based download manager with:
  • Multiple concurrent connections per file
  • Chunked downloads with resume support
  • Live progress bars with speed, ETA, percentage
  • Optional download speed limiting`,
	Args: cobra.ArbitraryArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		var urls []string

		// Collect URLs from --file flag
		if urlFile != "" {
			fileURLs, err := utils.ParseURLsFromFile(urlFile)
			if err != nil {
				return fmt.Errorf("failed to read URL file: %w", err)
			}
			urls = append(urls, fileURLs...)
		}

		// Collect URLs from positional arguments
		urls = append(urls, args...)

		if len(urls) == 0 {
			return fmt.Errorf("no URLs provided. Pass URLs as arguments or use --file")
		}

		// Validate URLs
		var validURLs []string
		for _, u := range urls {
			if utils.ValidateURL(u) {
				validURLs = append(validURLs, u)
			} else {
				fmt.Fprintf(os.Stderr, "⚠  Skipping invalid URL: %s\n", u)
			}
		}

		if len(validURLs) == 0 {
			return fmt.Errorf("no valid URLs to download")
		}

		// Parse speed limit
		var speedLimit int64
		if speed != "" {
			speedLimit = utils.ParseSpeed(speed)
			if speedLimit <= 0 {
				return fmt.Errorf("invalid speed value: %s (use e.g. 1MB, 500KB)", speed)
			}
		}

		// Ensure output directory exists
		if err := os.MkdirAll(outputDir, 0o755); err != nil {
			return fmt.Errorf("failed to create output directory: %w", err)
		}

		cfg := downloader.Config{
			MaxConn:      maxConn,
			SpeedLimit:   speedLimit,
			OutputDir:    outputDir,
			Resume:       resume,
			MaxFiles:     maxFiles,
			Retries:      retries,
			UseDirectIO:  useDirectIO,
			AdaptiveMode: adaptiveMode,
		}

		mgr := downloader.NewManager(cfg)
		return mgr.Run(validURLs)
	},
}

func init() {
	rootCmd.Flags().IntVar(&maxConn, "max-conn", 0, "Max connections per file (0 = auto: 4-16 based on file size)")
	rootCmd.Flags().StringVar(&speed, "speed", "", "Max speed limit (e.g. 1MB, 500KB). Empty = unlimited (full speed)")
	rootCmd.Flags().StringVar(&urlFile, "file", "", "Path to text file containing URLs (one per line)")
	rootCmd.Flags().StringVar(&outputDir, "output-dir", ".", "Directory to save downloads")
	rootCmd.Flags().BoolVar(&resume, "resume", true, "Enable resume support")
	rootCmd.Flags().IntVar(&maxFiles, "max-files", 3, "Max simultaneous file downloads")
	rootCmd.Flags().IntVar(&retries, "retries", 5, "Max retries per chunk on failure")
	rootCmd.Flags().BoolVar(&useDirectIO, "direct-io", true, "Use direct WriteAt (faster, no merge needed)")
	rootCmd.Flags().BoolVar(&adaptiveMode, "adaptive", false, "Dynamically adjust chunk count based on speed")
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
