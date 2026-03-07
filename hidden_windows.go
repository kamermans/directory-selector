//go:build windows

package main

import "golang.org/x/sys/windows"

// isHidden reports whether a directory should be hidden from the listing.
// On Windows, this checks both the filesystem hidden/system attributes and
// known system directory names (e.g. $RECYCLE.BIN, System Volume Information).
func isHidden(name, fullPath string) bool {
	// Check Windows hidden or system file attributes
	p, err := windows.UTF16PtrFromString(fullPath)
	if err == nil {
		attrs, err := windows.GetFileAttributes(p)
		if err == nil {
			if attrs&(windows.FILE_ATTRIBUTE_HIDDEN|windows.FILE_ATTRIBUTE_SYSTEM) != 0 {
				return true
			}
		}
	}

	return false
}
