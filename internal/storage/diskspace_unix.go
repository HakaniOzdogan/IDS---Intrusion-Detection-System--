//go:build unix

package storage

import (
	"path/filepath"
	"syscall"
)

func diskUsage(path string) (DiskUsage, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(filepath.Dir(path), &stat); err != nil {
		return DiskUsage{}, err
	}
	blockSize := uint64(stat.Bsize) //nolint:unconvert // Bsize's width differs by GOOS (int32 on darwin, int64 on linux)
	return DiskUsage{
		TotalBytes: stat.Blocks * blockSize,
		FreeBytes:  stat.Bavail * blockSize,
	}, nil
}
