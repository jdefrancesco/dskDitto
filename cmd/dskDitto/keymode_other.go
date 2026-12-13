//go:build !(darwin || dragonfly || freebsd || linux || netbsd || openbsd)

package main

import "errors"

// enterKeyMode is not supported here, so q does not stop a scan; ctrl+c
// still does.
func enterKeyMode(int) (func() error, error) {
	return nil, errors.New("reading single keys is not supported on this platform")
}
