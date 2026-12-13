package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/jdefrancesco/dskDitto/internal/dsklog"
	"github.com/muesli/cancelreader"
)

// keyReadSize is how many typed bytes are read at a time during a scan.
const keyReadSize = 64

// The terminal mode set while a scan watches for q is registered here, so
// the SIGINT handler can put the terminal back before it exits.
var (
	keyModeMu      sync.Mutex
	keyModeRestore func()
)

// watchScanKeys lets q stop a scan, as ctrl+c does. It does so only when
// wanted and when in is a terminal that dskDitto runs in the foreground of.
// While it watches, typed keys are not echoed, so they neither print over
// the progress line nor wait in the input for the results viewer.
//
// onQuit runs on the watching goroutine, after the terminal is put back.
// The returned stop ends the watch and puts the terminal back; call it
// before anything else reads the keyboard. Calling it again does nothing.
func watchScanKeys(in *os.File, wanted bool, onQuit func()) (stop func()) {
	if !wanted || !isTerminal(in) {
		return func() {}
	}
	return watchKeys(in, enterKeyMode, onQuit)
}

// keyModeSwitch puts the terminal on fd into key mode and returns how to
// undo that; enterKeyMode is the real one.
type keyModeSwitch func(fd int) (restore func() error, err error)

// watchKeys does the work of watchScanKeys on in, switching its mode with
// enter.
func watchKeys(in *os.File, enter keyModeSwitch, onQuit func()) (stop func()) {
	noop := func() {}
	restoreMode, err := enter(int(in.Fd())) // #nosec G115 -- file descriptors fit in an int
	if err != nil {
		debugf("q will not stop the scan: %v", err)
		return noop
	}
	// Register the restore at once, so no signal can end dskDitto with the
	// terminal left in key mode.
	restore := restoreOnce(restoreMode)
	setKeyModeRestore(restore)
	stopSignals := restoreOnSignals(restore, reraise)
	release := func() {
		stopSignals()
		setKeyModeRestore(nil)
		restore()
	}
	reader, err := cancelreader.NewReader(in)
	if err != nil {
		release()
		debugf("q will not stop the scan: watch the keyboard: %v", err)
		return noop
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		readQuitKey(reader, func() {
			restore()
			onQuit()
		})
	}()

	var once sync.Once
	return func() {
		once.Do(func() {
			reader.Cancel()
			<-done
			if err := reader.Close(); err != nil {
				debugf("close the keyboard watch: %v", err)
			}
			release()
		})
	}
}

// restoreOnSignals puts the terminal back before SIGTERM or SIGHUP ends
// dskDitto, then hands the signal to raise. (SIGINT is handled by
// signalHandler.) Signals dskDitto was started with ignored, as under
// nohup, stay ignored. The returned stop ends the watch.
func restoreOnSignals(restore func(), raise func(os.Signal)) (stop func()) {
	var watched []os.Signal
	for _, sig := range []os.Signal{syscall.SIGTERM, syscall.SIGHUP} {
		if !signal.Ignored(sig) {
			watched = append(watched, sig)
		}
	}
	if len(watched) == 0 {
		return func() {}
	}

	sigs := make(chan os.Signal, 1)
	done := make(chan struct{})
	signal.Notify(sigs, watched...)
	go func() {
		select {
		case sig := <-sigs:
			restore()
			raise(sig)
		case <-done:
		}
	}()

	var once sync.Once
	return func() {
		once.Do(func() {
			signal.Stop(sigs)
			close(done)
		})
	}
}

// reraise sends sig to dskDitto again with its default action back in
// place, so it ends the way the sender meant. If that fails it exits.
func reraise(sig os.Signal) {
	signal.Reset(sig)
	self, err := os.FindProcess(os.Getpid())
	if err == nil {
		err = self.Signal(sig)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "[!] %v: %v; quitting.\n", sig, err)
		os.Exit(1)
	}
}

// readQuitKey reads typed keys from r until q is pressed, then calls onQuit
// and returns. It also returns once r fails, as it does when canceled.
// Every other key is dropped.
func readQuitKey(r io.Reader, onQuit func()) {
	buf := make([]byte, keyReadSize)
	for {
		n, err := r.Read(buf)
		for _, b := range buf[:n] {
			if isQuitKey(b) {
				onQuit()
				return
			}
		}
		if err != nil {
			if !errors.Is(err, cancelreader.ErrCanceled) && !errors.Is(err, io.EOF) {
				debugf("read the keyboard: %v", err)
			}
			return
		}
	}
}

// isQuitKey reports whether b stops a running scan.
func isQuitKey(b byte) bool {
	return b == 'q' || b == 'Q'
}

// quitScan stops dskDitto when q is pressed during a scan, as ctrl+c does.
func quitScan() {
	fmt.Fprintln(os.Stderr, "[!] Quitting...")
	os.Exit(1)
}

// restoreOnce wraps restore so the terminal is put back at most once,
// whichever of stop, q or SIGINT gets there first.
func restoreOnce(restore func() error) func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			if err := restore(); err != nil {
				fmt.Fprintf(os.Stderr, "warning: %v\n", err)
			}
		})
	}
}

func setKeyModeRestore(restore func()) {
	keyModeMu.Lock()
	defer keyModeMu.Unlock()
	keyModeRestore = restore
}

// restoreKeyMode puts the terminal back if a scan changed it. It is safe to
// call at any time.
func restoreKeyMode() {
	keyModeMu.Lock()
	restore := keyModeRestore
	keyModeRestore = nil
	keyModeMu.Unlock()
	if restore != nil {
		restore()
	}
}

func debugf(format string, args ...any) {
	if dsklog.Dlogger != nil {
		dsklog.Dlogger.Debugf(format, args...)
	}
}
