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

// AddFileBar creates a multi-progress bar for a file download with enhanced decorators.
// totalBytes is the total file size. name is the display name for the bar.
func AddFileBar(p *mpb.Progress, name string, totalBytes int64) *mpb.Bar {
	// Truncate long filenames
	displayName := name
	if len(displayName) > 30 {
		displayName = displayName[:12] + "…" + displayName[len(displayName)-17:]
	}

	return p.AddBar(totalBytes,
		mpb.PrependDecorators(
			decor.Name(fmt.Sprintf("%-31s", displayName), decor.WCSyncSpaceR),
			decor.CountersKibiByte("% .2f / % .2f", decor.WCSyncSpace),
		),
		mpb.AppendDecorators(
			decor.NewPercentage("%.1f%%", decor.WCSyncSpace),
			decor.Name(" │ "),
			decor.AverageSpeed(decor.SizeB1024(0), "% .2f", decor.WCSyncSpace),
			decor.Name(" │ ETA: "),
			decor.AverageETA(decor.ET_STYLE_GO, decor.WCSyncSpace),
		),
		mpb.BarFillerClearOnComplete(),
	)
}
