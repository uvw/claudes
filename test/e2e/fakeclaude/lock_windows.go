//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// allBytes locks the whole file, as Go's own cmd/go does.
const allBytes = ^uint32(0)

func lockFile(f *os.File) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK, 0, allBytes, allBytes, new(windows.Overlapped))
}

// unlockFile frees the lock at once. Closing the file frees it too, but
// Windows promises only to do that eventually.
func unlockFile(f *os.File) error {
	return windows.UnlockFileEx(windows.Handle(f.Fd()), 0, allBytes, allBytes, new(windows.Overlapped))
}
