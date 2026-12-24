//go:build !linux

package telemetry

import (
	"runtime"
	"time"
)

type Collector struct {
	startedAt time.Time
}

func NewCollector() *Collector {
	return &Collector{startedAt: time.Now()}
}

func (c *Collector) Sample() Snapshot {
	n := runtime.NumCPU()
	return Snapshot{
		CPUCores:   n,
		CPUThreads: n,
		UptimeSec:  int64(time.Since(c.startedAt).Seconds()),
	}
}
