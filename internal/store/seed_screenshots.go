package store

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
)

// ScreenshotURL captures a full-page screenshot of the given URL and returns the bytes.
// It uses a short timeout context and a headless Chrome instance.
func ScreenshotURL(url string, timeout time.Duration) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// create chrome context
	cctx, ccancel := chromedp.NewContext(ctx)
	defer ccancel()

	var buf []byte
	// run tasks
	if err := chromedp.Run(cctx,
		chromedp.Navigate(url),
		// wait for network to be idle
		chromedp.Sleep(500*time.Millisecond),
		chromedp.FullScreenshot(&buf, 90),
	); err != nil {
		return nil, fmt.Errorf("chromedp run: %w", err)
	}

	return buf, nil
}
