//go:build windows

package storage

import (
	"path/filepath"

	"golang.org/x/sys/windows"
)

func diskUsage(path string) (DiskUsage, error) {
	dir := filepath.Dir(path)
	dirPtr, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return DiskUsage{}, err
	}

	var freeBytesAvailable, totalBytes, totalFreeBytes uint64
	if err := windows.GetDiskFreeSpaceEx(dirPtr, &freeBytesAvailable, &totalBytes, &totalFreeBytes); err != nil {
		return DiskUsage{}, err
	}
	return DiskUsage{TotalBytes: totalBytes, FreeBytes: freeBytesAvailable}, nil
}
