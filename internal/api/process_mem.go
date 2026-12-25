package api

import (
	"os"
	"runtime"
	"strconv"
	"strings"
)

func parseProcStatmRSS(raw string, pageSize int) (int64, bool) {
	if pageSize <= 0 {
		return 0, false
	}
	fields := strings.Fields(raw)
	if len(fields) < 2 {
		return 0, false
	}
	rssPages, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil || rssPages <= 0 {
		return 0, false
	}
	return rssPages * int64(pageSize), true
}

func readProcessRSSBytes() int64 {
	if runtime.GOOS == "linux" {
		if data, err := os.ReadFile("/proc/self/statm"); err == nil {
			if rss, ok := parseProcStatmRSS(string(data), os.Getpagesize()); ok {
				return rss
			}
		}
	}
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	return int64(memStats.Sys)
}
