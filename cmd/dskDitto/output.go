package main

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/pterm/pterm"
)

// Status messages go to stderr so stdout carries only results (--text,
// --bullet, --version, --completion), which can then be piped or redirected.
var (
	infoMsg    = pterm.Info.WithWriter(os.Stderr)
	successMsg = pterm.Success.WithWriter(os.Stderr)
	errorMsg   = pterm.Error.WithWriter(os.Stderr)
	warnMsg    = pterm.Warning.WithWriter(os.Stderr)
)

const (
	progressFrameDelay = 120 * time.Millisecond
	clearLine          = "\r\x1b[K"
)

var progressFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// progressReporter shows what a running scan is doing.
type progressReporter interface {
	update(text string)
	stop()
}

// startProgress shows a spinner on w that erases itself when stopped. Off a
// terminal (interactive false) nothing is shown, so logs and pipes stay clean.
func startProgress(w io.Writer, interactive bool) progressReporter {
	if !interactive {
		return silentProgress{}
	}
	p := &spinnerProgress{w: w, done: make(chan struct{})}
	p.wg.Add(1)
	go p.run()
	return p
}

// isTerminal reports whether f is a terminal rather than a file or pipe.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

type silentProgress struct{}

func (silentProgress) update(string) {}
func (silentProgress) stop()         {}

// spinnerProgress redraws one line on w until stopped. Only its goroutine
// writes while it runs, and stop waits for that goroutine before clearing
// the line, so nothing is drawn after the scan ends.
type spinnerProgress struct {
	w        io.Writer
	mu       sync.Mutex
	text     string
	done     chan struct{}
	wg       sync.WaitGroup
	stopOnce sync.Once
}

func (p *spinnerProgress) run() {
	defer p.wg.Done()
	ticker := time.NewTicker(progressFrameDelay)
	defer ticker.Stop()
	for frame := 0; ; frame++ {
		p.draw(progressFrames[frame%len(progressFrames)])
		select {
		case <-p.done:
			return
		case <-ticker.C:
		}
	}
}

func (p *spinnerProgress) draw(frame string) {
	p.mu.Lock()
	text := p.text
	p.mu.Unlock()
	// A frame that fails to draw is simply skipped; the next one tries again.
	_, _ = fmt.Fprintf(p.w, "%s%s %s", clearLine, pterm.LightCyan(frame), text)
}

func (p *spinnerProgress) update(text string) {
	p.mu.Lock()
	p.text = text
	p.mu.Unlock()
}

func (p *spinnerProgress) stop() {
	p.stopOnce.Do(func() {
		close(p.done)
		p.wg.Wait()
		// Erasing the progress line is cosmetic, so a failure is not reported.
		_, _ = fmt.Fprint(p.w, clearLine)
	})
}

// scanSummaryWanted reports whether the scan statistics should be printed:
// only on request, since a successful scan is otherwise quiet.
func scanSummaryWanted(opts commandOptions) bool {
	return opts.stats || opts.timeOnly
}

// writeScanSummary writes how many files the scan looked at and how long it
// took.
func writeScanSummary(w io.Writer, stats scanStats, fuzzyMode, shallowMode bool) {
	summary := fmt.Sprintf("Scanned %s files, sampled %s candidates, fully hashed %s in %s",
		pterm.LightWhite(stats.scannedFiles), pterm.LightWhite(stats.sampledFiles),
		pterm.LightWhite(stats.fullHashedFiles), pterm.LightWhite(stats.duration))
	if fuzzyMode {
		summary = fmt.Sprintf("Scanned %s files, fuzzy-signatured %s (skipped %s) in %s",
			pterm.LightWhite(stats.scannedFiles), pterm.LightWhite(stats.fuzzyProcessed),
			pterm.LightWhite(stats.fuzzySkipped), pterm.LightWhite(stats.duration))
	} else if shallowMode {
		summary = fmt.Sprintf("Scanned %s files by name in %s",
			pterm.LightWhite(stats.scannedFiles), pterm.LightWhite(stats.duration))
	}
	successMsg.WithWriter(w).Println(summary)
}
