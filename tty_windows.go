//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// savedStdinMode holds the console input mode captured before bubbletea runs,
// so we can restore it exactly as the parent shell had it.
var savedStdinMode uint32

// openTTY returns input and output files for TUI rendering on Windows.
// We use os.Stdin for input so bubbletea operates on the same console handle
// the parent shell uses. Only output goes to CONOUT$ since the selected path
// is printed to os.Stdout for shell integration.
func openTTY() (input *os.File, output *os.File, closeFn func(), err error) {
	conout, outErr := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if outErr != nil {
		// Fallback for Git Bash / mintty
		return os.Stdin, os.Stderr, func() {}, nil
	}

	// Save the parent shell's console input mode before bubbletea changes it
	_ = windows.GetConsoleMode(windows.Handle(os.Stdin.Fd()), &savedStdinMode)

	return os.Stdin, conout, func() { conout.Close() }, nil
}

// flushConsoleInput restores the parent shell's console input mode and drains
// any residual key events. Bubbletea sets raw mode on the console input buffer
// and may not restore it perfectly, causing the parent shell to hang.
func flushConsoleInput() {
	h := windows.Handle(os.Stdin.Fd())

	// Flush any leftover input events
	_ = windows.FlushConsoleInputBuffer(h)

	// Restore the exact console mode the parent shell had before we started
	if savedStdinMode != 0 {
		_ = windows.SetConsoleMode(h, savedStdinMode)
	}
}
