package main

import (
	"os"
	"path/filepath"
	"syscall"
)

func isLink(fi os.FileInfo) bool {
	if fi == nil || fi.Mode()&os.ModeSymlink != 0 {
		return true
	}
	a, ok := fi.Sys().(*syscall.Win32FileAttributeData)
	return !ok || a.FileAttributes&0x400 != 0
}
func localRoot(p string) bool { v := filepath.VolumeName(p); return len(v) == 2 && v[1] == ':' }
