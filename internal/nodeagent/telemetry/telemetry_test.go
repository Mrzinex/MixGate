package telemetry

import (
	"math"
	"runtime"
	"testing"
)

func TestParseMemInfoAndSwap(t *testing.T) {
	sample := `
MemTotal:       16384000 kB
MemFree:         2048000 kB
MemAvailable:   10240000 kB
Buffers:          512000 kB
Cached:          4096000 kB
SwapTotal:       4194304 kB
SwapFree:        3145728 kB
`
	ramUsed, ramTotal, ramPct, swapUsed, swapTotal, swapPct := ParseMemInfo(sample)
	if ramTotal != 16384000*1024 {
		t.Fatalf("unexpected ramTotal: %d", ramTotal)
	}
	wantRamUsed := int64(16384000-10240000) * 1024
	if ramUsed != wantRamUsed {
		t.Fatalf("unexpected ramUsed: got %d want %d", ramUsed, wantRamUsed)
	}
	if math.Abs(ramPct-37.5) > 0.01 {
		t.Fatalf("unexpected ramPct: %.2f", ramPct)
	}
	if swapTotal != 4194304*1024 {
		t.Fatalf("unexpected swapTotal: %d", swapTotal)
	}
	wantSwapUsed := int64(4194304-3145728) * 1024
	if swapUsed != wantSwapUsed {
		t.Fatalf("unexpected swapUsed: got %d want %d", swapUsed, wantSwapUsed)
	}
	if math.Abs(swapPct-25.0) > 0.01 {
		t.Fatalf("unexpected swapPct: %.2f", swapPct)
	}
}

func TestParseCPUInfoAndStat(t *testing.T) {
	cpuInfo := `
processor	: 0
physical id	: 0
core id		: 0
cpu cores	: 2
model name	: AMD EPYC 7763 64-Core Processor
cpu MHz		: 3245.500

processor	: 1
physical id	: 0
core id		: 0
cpu cores	: 2
model name	: AMD EPYC 7763 64-Core Processor
cpu MHz		: 3245.500

processor	: 2
physical id	: 0
core id		: 1
cpu cores	: 2
model name	: AMD EPYC 7763 64-Core Processor
cpu MHz		: 3245.500

processor	: 3
physical id	: 0
core id		: 1
cpu cores	: 2
model name	: AMD EPYC 7763 64-Core Processor
cpu MHz		: 3245.500
`
	cores, threads, ghz := ParseCPUInfo(cpuInfo, "")
	if cores != 2 || threads != 4 {
		t.Fatalf("expected 2 cores / 4 threads, got %d / %d", cores, threads)
	}
	if math.Abs(ghz-3.25) > 0.02 {
		t.Fatalf("expected ~3.25 GHz, got %.2f", ghz)
	}

	coresSys, threadsSys, ghzSys := ParseCPUInfo("processor : 0\nprocessor : 1\n", "3600000")
	if coresSys != 2 || threadsSys != 2 || math.Abs(ghzSys-3.60) > 0.01 {
		t.Fatalf("unexpected sysfs freq parse: cores=%d threads=%d ghz=%.2f", coresSys, threadsSys, ghzSys)
	}

	idle, total, ok := ParseCPUStat("cpu  100 20 30 800 50 0 0 0 0 0\n")
	if !ok || idle != 850 || total != 1000 {
		t.Fatalf("unexpected cpu stat: ok=%v idle=%d total=%d", ok, idle, total)
	}
	if up := ParseUptime("12345.67 98765.43\n"); up != 12345 {
		t.Fatalf("unexpected uptime: %d", up)
	}
}

func TestCollectorSample(t *testing.T) {
	c := NewCollector()
	snap := c.Sample()
	if snap.CPUCores <= 0 || snap.CPUThreads <= 0 {
		t.Fatalf("expected positive cpu cores/threads, got %d/%d", snap.CPUCores, snap.CPUThreads)
	}
	if runtime.GOOS == "linux" {
		if snap.RAMTotalBytes <= 0 || snap.DiskTotalBytes <= 0 {
			t.Fatalf("expected positive Linux RAM/Disk totals, got ram=%d disk=%d", snap.RAMTotalBytes, snap.DiskTotalBytes)
		}
	}
}
