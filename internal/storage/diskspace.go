package storage

// DiskUsage is a snapshot of free/total space on the filesystem holding a
// given path.
type DiskUsage struct {
	TotalBytes uint64
	FreeBytes  uint64
}

// UsedPercent returns how full the filesystem is, 0-100. 0 total (a lookup
// that couldn't determine size) reports 0 rather than dividing by zero.
func (u DiskUsage) UsedPercent() float64 {
	if u.TotalBytes == 0 {
		return 0
	}
	used := u.TotalBytes - u.FreeBytes
	return float64(used) / float64(u.TotalBytes) * 100
}

// CheckDiskSpace reports the disk usage for the filesystem holding path
// (typically the directory containing storage.path from config), and
// whether it's at or above warnThresholdPercent — the operational trigger
// md/09-STORAGE.md 8.4 calls for ("disk doluluk kontrolü ve uyarı
// mekanizması"): idsd itself doesn't stop writing when disk fills up (that
// failure mode is handled by SQLite returning a write error, which the
// normal Save/SaveBatch error paths already surface), this is for
// proactively warning an operator before that happens.
func CheckDiskSpace(path string, warnThresholdPercent float64) (usage DiskUsage, warn bool, err error) {
	usage, err = diskUsage(path)
	if err != nil {
		return DiskUsage{}, false, err
	}
	return usage, usage.UsedPercent() >= warnThresholdPercent, nil
}
