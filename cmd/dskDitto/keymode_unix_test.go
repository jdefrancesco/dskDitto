//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package main

import (
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

func TestKeyModeTermiosReadsKeysWithoutEcho(t *testing.T) {
	original := unix.Termios{Lflag: unix.ICANON | unix.ECHO | unix.ISIG | unix.IEXTEN}

	keys := keyModeTermios(original)

	if keys.Lflag&(unix.ICANON|unix.ECHO) != 0 {
		t.Fatalf("expected line editing and echo off, Lflag=%#x", keys.Lflag)
	}
	if keys.Lflag&unix.ISIG == 0 {
		t.Fatalf("expected ctrl+c to keep raising SIGINT")
	}
	if keys.Cc[unix.VMIN] != 1 || keys.Cc[unix.VTIME] != 0 {
		t.Fatalf("expected reads to return each key, VMIN=%d VTIME=%d", keys.Cc[unix.VMIN], keys.Cc[unix.VTIME])
	}
	if original.Lflag&(unix.ICANON|unix.ECHO) == 0 {
		t.Fatalf("expected the original settings to be left unchanged")
	}
}

func TestEnterKeyModeRefusesAPipe(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	if _, err := enterKeyMode(int(r.Fd())); err == nil {
		t.Fatalf("expected an error for a pipe")
	}
}
