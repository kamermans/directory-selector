//go:build !windows

package main

// isHidden reports whether a directory should be hidden from the listing.
// On Unix (macOS/Linux), no directories are hidden — dot-prefixed directories
// like .config, .ssh, .local are commonly used and user-managed.
func isHidden(_, _ string) bool {
	return false
}
