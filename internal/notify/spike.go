package notify

import (
	"sync"
	"time"
)

type trafficSample struct {
	at    time.Time
	bytes int64
}

type SpikeDetector struct {
	mu        sync.Mutex
	samples   map[int64][]trafficSample
	lastAlert map[int64]time.Time
}

func NewSpikeDetector() *SpikeDetector {
	return &SpikeDetector{
		samples:   make(map[int64][]trafficSample),
		lastAlert: make(map[int64]time.Time),
	}
}

func (d *SpikeDetector) RecordDelta(clientID int64, deltaBytes int64, now time.Time, cfg TrafficSpikeConfig) (bool, int64) {
	if !cfg.Enabled || cfg.ThresholdGB <= 0 || clientID <= 0 || deltaBytes <= 0 {
		return false, 0
	}
	windowMin := cfg.WindowMinutes
	if windowMin <= 0 {
		windowMin = 60
	}
	cooldownMin := cfg.CooldownMinutes
	if cooldownMin <= 0 {
		cooldownMin = 60
	}
	window := time.Duration(windowMin) * time.Minute
	cooldown := time.Duration(cooldownMin) * time.Minute
	cutoff := now.Add(-window)

	d.mu.Lock()
	defer d.mu.Unlock()

	cur := d.samples[clientID]
	kept := cur[:0]
	var total int64
	for _, s := range cur {
		if !s.at.Before(cutoff) {
			kept = append(kept, s)
			total += s.bytes
		}
	}
	kept = append(kept, trafficSample{at: now, bytes: deltaBytes})
	total += deltaBytes
	d.samples[clientID] = kept

	thresholdBytes := int64(cfg.ThresholdGB * 1024 * 1024 * 1024)
	if thresholdBytes <= 0 || total < thresholdBytes {
		return false, total
	}
	if last, ok := d.lastAlert[clientID]; ok && now.Sub(last) < cooldown {
		return false, total
	}
	d.lastAlert[clientID] = now
	return true, total
}
