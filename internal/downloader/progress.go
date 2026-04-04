package downloader

import (
	"fmt"

	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
)

// NewProgressContainer creates a new mpb progress container.
func NewProgressContainer() *mpb.Progress {
	return mpb.New(
		mpb.WithAutoRefresh(),
	)
}

// AddFileBar creates a multi-progress bar for a file download.
// totalBytes is the total file size. name is the display name for the bar.
func AddFileBar(p *mpb.Progress, name string, totalBytes int64) *mpb.Bar {
	// Truncate long filenames
	displayName := name
	if len(displayName) > 35 {
		displayName = displayName[:15] + "…" + displayName[len(displayName)-19:]
	}

	return p.AddBar(totalBytes,
		mpb.PrependDecorators(
			decor.Name(fmt.Sprintf("%-36s", displayName), decor.WCSyncSpaceR),
			decor.CountersKibiByte("% .2f / % .2f", decor.WCSyncSpace),
		),
		mpb.AppendDecorators(
			decor.Percentage(decor.WC{W: 6}),
			decor.Name(" | "),
			decor.AverageSpeed(decor.SizeB1024(0), "% .2f", decor.WCSyncSpace),
			decor.Name(" | ETA: "),
			decor.AverageETA(decor.ET_STYLE_MMSS, decor.WCSyncSpace),
		),
		mpb.BarFillerClearOnComplete(),
	)
}
