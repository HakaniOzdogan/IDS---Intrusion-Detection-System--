package storage

import "time"

func unixNanoToTime(ns int64) time.Time {
	return time.Unix(0, ns).UTC()
}
