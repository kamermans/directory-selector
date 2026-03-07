//go:build windows

package main

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	kernel32                    = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode          = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode          = kernel32.NewProc("SetConsoleMode")
	procFlushConsoleInputBuffer = kernel32.NewProc("FlushConsoleInputBuffer")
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
	procGetConsoleMode.Call(os.Stdin.Fd(), uintptr(unsafe.Pointer(&savedStdinMode)))

	return os.Stdin, conout, func() { conout.Close() }, nil
}

// flushConsoleInput restores the parent shell's console input mode and drains
// any residual key events. Bubbletea sets raw mode on the console input buffer
// and may not restore it perfectly, causing the parent shell to hang.
func flushConsoleInput() {
	h := os.Stdin.Fd()

	// Flush any leftover input events
	procFlushConsoleInputBuffer.Call(h)

	// Restore the exact console mode the parent shell had before we started
	if savedStdinMode != 0 {
		procSetConsoleMode.Call(h, uintptr(savedStdinMode))
	}
}
