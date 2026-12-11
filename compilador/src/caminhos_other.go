//go:build !windows

package main

import (
	"os"
	"path/filepath"
)

func isLink(fi os.FileInfo) bool { return fi == nil || fi.Mode()&os.ModeSymlink != 0 }
func localRoot(p string) bool    { return filepath.IsAbs(p) }
