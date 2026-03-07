//go:build !windows

package main

import "os"

// openTTY returns input and output files for TUI rendering on Unix (macOS, Linux).
// /dev/tty works in bash, zsh, fish, and other shells on both macOS and Linux.
// The returned closeFn should be deferred by the caller to clean up opened files.
func openTTY() (input *os.File, output *os.File, closeFn func(), err error) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return nil, nil, nil, err
	}
	return tty, tty, func() { tty.Close() }, nil
}

// flushConsoleInput is a no-op on Unix.
func flushConsoleInput() {}
