//go:build windows

package hids

import "os"

// fileOwner returns "" on Windows: os.FileInfo has no portable ownership
// SID accessor without extra syscalls, and FIM's core content/permission
// detection doesn't depend on it.
func fileOwner(fi os.FileInfo) string {
	return ""
}
