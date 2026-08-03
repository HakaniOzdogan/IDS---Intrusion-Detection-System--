//go:build linux || darwin

package hids

import (
	"os"
	"strconv"
	"syscall"
)

// fileOwner returns "uid:gid" on platforms that support POSIX ownership.
func fileOwner(fi os.FileInfo) string {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	return strconv.FormatUint(uint64(st.Uid), 10) + ":" + strconv.FormatUint(uint64(st.Gid), 10)
}
