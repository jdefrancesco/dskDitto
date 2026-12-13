package main

import (
	"errors"
	"os"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func TestReadQuitKey(t *testing.T) {
	tests := []struct {
		name     string
		typed    string
		wantQuit bool
	}{
		{"q quits", "q", true},
		{"Q quits", "Q", true},
		{"q after other keys quits", "jkd q", true},
		{"other keys are dropped", "dLR\r\n", false},
		{"nothing typed", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var quits atomic.Int32

			readQuitKey(strings.NewReader(tt.typed), func() { quits.Add(1) })

			if got := quits.Load() == 1; got != tt.wantQuit {
				t.Fatalf("quit called %d times, want quit=%v", quits.Load(), tt.wantQuit)
			}
		})
	}
}

func TestReadQuitKeyStopsAtTheFirstQ(t *testing.T) {
	var quits atomic.Int32

	readQuitKey(strings.NewReader("qqq"), func() { quits.Add(1) })

	if quits.Load() != 1 {
		t.Fatalf("quit called %d times, want once", quits.Load())
	}
}

func TestWatchScanKeysIsANoOpWhenNotWanted(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	stop := watchScanKeys(r, false, func() { t.Fatalf("quit should not be called") })
	stop()
	stop()

	if _, err := w.WriteString("q"); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func TestWatchScanKeysIgnoresInputThatIsNotATerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	stop := watchScanKeys(r, true, func() { t.Fatalf("quit should not be called") })
	defer stop()

	if keyModeActive() {
		t.Fatalf("expected the terminal mode to be left alone for a pipe")
	}
}

// keyModeActive reports whether a scan left the terminal in key mode.
func keyModeActive() bool {
	keyModeMu.Lock()
	defer keyModeMu.Unlock()
	return keyModeRestore != nil
}

func TestRestoreKeyModeRunsTheRegisteredRestoreOnce(t *testing.T) {
	var restores atomic.Int32
	setKeyModeRestore(func() { restores.Add(1) })

	restoreKeyMode()
	restoreKeyMode()

	if restores.Load() != 1 {
		t.Fatalf("restore ran %d times, want once", restores.Load())
	}
	if keyModeActive() {
		t.Fatalf("expected no restore to be left registered")
	}
}

// fakeKeyMode stands in for switching a terminal's mode, counting restores.
type fakeKeyMode struct {
	restores atomic.Int32
	err      error
}

func (f *fakeKeyMode) enter(int) (func() error, error) {
	if f.err != nil {
		return nil, f.err
	}
	return func() error { f.restores.Add(1); return nil }, nil
}

func newKeyPipe(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	t.Cleanup(func() {
		r.Close()
		w.Close()
	})
	return r, w
}

func TestWatchKeysQuitsOnQWithTheTerminalPutBack(t *testing.T) {
	r, w := newKeyPipe(t)
	mode := &fakeKeyMode{}
	quit := make(chan int32, 1)

	stop := watchKeys(r, mode.enter, func() { quit <- mode.restores.Load() })
	if !keyModeActive() {
		t.Fatalf("expected the restore to be registered for the signal handler")
	}
	if _, err := w.WriteString("xq"); err != nil {
		t.Fatalf("write: %v", err)
	}

	select {
	case restoresBeforeQuit := <-quit:
		if restoresBeforeQuit != 1 {
			t.Fatalf("terminal restored %d times before quitting, want 1", restoresBeforeQuit)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("q did not quit")
	}
	stop()
	if got := mode.restores.Load(); got != 1 {
		t.Fatalf("terminal restored %d times, want 1", got)
	}
	if keyModeActive() {
		t.Fatalf("expected stop to unregister the restore")
	}
}

func TestWatchKeysStopPutsTheTerminalBack(t *testing.T) {
	r, _ := newKeyPipe(t)
	mode := &fakeKeyMode{}

	stop := watchKeys(r, mode.enter, func() { t.Errorf("quit should not be called") })
	stop()
	stop()

	if got := mode.restores.Load(); got != 1 {
		t.Fatalf("terminal restored %d times, want 1", got)
	}
	if keyModeActive() {
		t.Fatalf("expected stop to unregister the restore")
	}
}

func TestWatchKeysLeavesTheTerminalAloneWhenItCannotSwitch(t *testing.T) {
	r, _ := newKeyPipe(t)
	mode := &fakeKeyMode{err: errors.New("not a terminal")}

	stop := watchKeys(r, mode.enter, func() { t.Errorf("quit should not be called") })
	stop()

	if keyModeActive() || mode.restores.Load() != 0 {
		t.Fatalf("expected nothing to restore")
	}
}

func TestRestoreOnceRunsOnceEvenWhenRestoringFails(t *testing.T) {
	var calls atomic.Int32
	restore := restoreOnce(func() error {
		calls.Add(1)
		return errors.New("terminal gone")
	})

	restore()
	restore()

	if calls.Load() != 1 {
		t.Fatalf("restore ran %d times, want once", calls.Load())
	}
}

func TestRestoreOnSignalsPutsTheTerminalBackThenRaises(t *testing.T) {
	var restores atomic.Int32
	raised := make(chan int32, 1)
	stop := restoreOnSignals(func() { restores.Add(1) }, func(sig os.Signal) {
		if sig != syscall.SIGHUP {
			t.Errorf("raised %v, want SIGHUP", sig)
		}
		raised <- restores.Load()
	})
	defer stop()

	if err := syscall.Kill(os.Getpid(), syscall.SIGHUP); err != nil {
		t.Fatalf("send SIGHUP: %v", err)
	}

	select {
	case restoresBeforeRaise := <-raised:
		if restoresBeforeRaise != 1 {
			t.Fatalf("terminal restored %d times before the signal was raised, want 1", restoresBeforeRaise)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("the signal was not handled")
	}
}

func TestRestoreOnSignalsStopLeavesTheTerminalAlone(t *testing.T) {
	var restores atomic.Int32

	stop := restoreOnSignals(func() { restores.Add(1) }, func(os.Signal) { t.Errorf("nothing should be raised") })
	stop()

	if restores.Load() != 0 {
		t.Fatalf("restore ran %d times, want none", restores.Load())
	}
}
