package store

import (
	"log"
	"sync"
	"time"
)

// ScreenshotTask represents a job to capture a URL and upload bytes elsewhere (uploader omitted here).
type ScreenshotTask struct {
	URL      string
	Filename string
	Timeout  time.Duration
}

// ScreenshotWorker is a simple background worker that processes screenshot tasks.
type ScreenshotWorker struct {
	wg      sync.WaitGroup
	tasks   chan ScreenshotTask
	quit    chan struct{}
	running bool
}

func NewScreenshotWorker(buffer int) *ScreenshotWorker {
	return &ScreenshotWorker{
		tasks: make(chan ScreenshotTask, buffer),
		quit:  make(chan struct{}),
	}
}

func (w *ScreenshotWorker) Start(concurrency int) {
	if w.running {
		return
	}
	w.running = true
	for i := 0; i < concurrency; i++ {
		w.wg.Add(1)
		go func() {
			defer w.wg.Done()
			for {
				select {
				case t := <-w.tasks:
					// capture with chromedp
					buf, err := ScreenshotURL(t.URL, t.Timeout)
					if err != nil {
						log.Printf("screenshot error: %v", err)
						continue
					}
					// TODO: upload buf to S3 (uploader function not implemented here)
					_ = buf
				case <-w.quit:
					return
				}
			}
		}()
	}
}

func (w *ScreenshotWorker) Stop() {
	close(w.quit)
	w.wg.Wait()
	w.running = false
}

func (w *ScreenshotWorker) Enqueue(t ScreenshotTask) {
	w.tasks <- t
}
