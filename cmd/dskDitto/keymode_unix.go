//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package main

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"
)

// errBackground is returned when dskDitto does not own the terminal: changing
// its mode from the background would stop the process.
var errBackground = errors.New("not the terminal's foreground process")

// enterKeyMode switches the terminal on fd to hand over each key as it is
// typed, without echoing it, and returns a function that puts the terminal
// back as it was. ctrl+c still raises SIGINT.
func enterKeyMode(fd int) (restore func() error, err error) {
	foreground, err := unix.IoctlGetInt(fd, unix.TIOCGPGRP)
	if err != nil {
		return nil, fmt.Errorf("read the terminal's foreground group: %w", err)
	}
	if foreground != unix.Getpgrp() {
		return nil, errBackground
	}
	saved, err := unix.IoctlGetTermios(fd, ioctlGetTermios)
	if err != nil {
		return nil, fmt.Errorf("read the terminal mode: %w", err)
	}
	keys := keyModeTermios(*saved)
	if err := unix.IoctlSetTermios(fd, ioctlSetTermios, &keys); err != nil {
		return nil, fmt.Errorf("set the terminal mode: %w", err)
	}
	return func() error {
		if err := unix.IoctlSetTermios(fd, ioctlSetTermios, saved); err != nil {
			return fmt.Errorf("restore the terminal mode: %w", err)
		}
		return nil
	}, nil
}

// keyModeTermios returns a copy of t that delivers each key as typed and
// does not echo it. Signals such as ctrl+c are left on.
func keyModeTermios(t unix.Termios) unix.Termios {
	t.Lflag &^= unix.ICANON | unix.ECHO
	t.Cc[unix.VMIN] = 1
	t.Cc[unix.VTIME] = 0
	return t
}
