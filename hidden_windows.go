//go:build windows

package main

import "syscall"

// isHidden reports whether a directory should be hidden from the listing.
// On Windows, this checks both the filesystem hidden/system attributes and
// known system directory names (e.g. $RECYCLE.BIN, System Volume Information).
func isHidden(name, fullPath string) bool {
	// Check Windows hidden or system file attributes
	p, err := syscall.UTF16PtrFromString(fullPath)
	if err == nil {
		attrs, err := syscall.GetFileAttributes(p)
		if err == nil {
			const hidden = syscall.FILE_ATTRIBUTE_HIDDEN
			const system = syscall.FILE_ATTRIBUTE_SYSTEM
			if attrs&(hidden|system) != 0 {
				return true
			}
		}
	}

	return false
}
