package telemetry

import (
	"bufio"
	"math"
	"strconv"
	"strings"
)

type Snapshot struct {
	CPUUsage       float64
	CPUCores       int
	CPUThreads     int
	CPUGHz         float64
	RAMUsage       float64
	RAMUsedBytes   int64
	RAMTotalBytes  int64
	SwapUsage      float64
	SwapUsedBytes  int64
	SwapTotalBytes int64
	DiskUsage      float64
	DiskUsedBytes  int64
	DiskTotalBytes int64
	DiskFreeBytes  int64
	NetRxRate      int64
	NetTxRate      int64
	UptimeSec      int64
	TCPConnections int
	UDPConnections int
}

func ParseCPUStat(raw string) (idle uint64, total uint64, ok bool) {
	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 5 || fields[0] != "cpu" {
			continue
		}
		for i := 1; i < len(fields); i++ {
			val, err := strconv.ParseUint(fields[i], 10, 64)
			if err != nil {
				continue
			}
			total += val
			if i == 4 || i == 5 {
				idle += val
			}
		}
		return idle, total, total > 0
	}
	return 0, 0, false
}

func ParseMemInfo(raw string) (ramUsed, ramTotal int64, ramPct float64, swapUsed, swapTotal int64, swapPct float64) {
	var memTotalKB, memAvailKB, memFreeKB, buffersKB, cachedKB uint64
	var hasAvail bool
	var swapTotalKB, swapFreeKB uint64

	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		key, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			continue
		}
		val, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			continue
		}
		switch strings.TrimSpace(key) {
		case "MemTotal":
			memTotalKB = val
		case "MemAvailable":
			memAvailKB = val
			hasAvail = true
		case "MemFree":
			memFreeKB = val
		case "Buffers":
			buffersKB = val
		case "Cached":
			cachedKB = val
		case "SwapTotal":
			swapTotalKB = val
		case "SwapFree":
			swapFreeKB = val
		}
	}

	if memTotalKB > 0 {
		var usedKB uint64
		if hasAvail {
			if memTotalKB > memAvailKB {
				usedKB = memTotalKB - memAvailKB
			}
		} else {
			reclaim := memFreeKB + buffersKB + cachedKB
			if memTotalKB > reclaim {
				usedKB = memTotalKB - reclaim
			}
		}
		ramTotal = int64(memTotalKB) * 1024
		ramUsed = int64(usedKB) * 1024
		ramPct = float64(usedKB) / float64(memTotalKB) * 100.0
	}

	if swapTotalKB > 0 {
		var usedSwapKB uint64
		if swapTotalKB > swapFreeKB {
			usedSwapKB = swapTotalKB - swapFreeKB
		}
		swapTotal = int64(swapTotalKB) * 1024
		swapUsed = int64(usedSwapKB) * 1024
		swapPct = float64(usedSwapKB) / float64(swapTotalKB) * 100.0
	}

	return ramUsed, ramTotal, ramPct, swapUsed, swapTotal, swapPct
}

func ParseCPUInfo(raw string, sysMaxFreqKHzRaw string) (cores int, threads int, ghz float64) {
	type coreKey struct {
		phys string
		core string
	}
	uniqueCores := make(map[coreKey]struct{})
	physCoresDeclared := make(map[string]int)

	curPhys := "0"
	curCore := ""
	var maxMHz float64
	var sumMHz float64
	var countMHz int
	var modelGHz float64

	flushBlock := func() {
		if curCore != "" {
			uniqueCores[coreKey{phys: curPhys, core: curCore}] = struct{}{}
		}
		curPhys = "0"
		curCore = ""
	}

	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			flushBlock()
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(k))
		val := strings.TrimSpace(v)

		switch key {
		case "processor":
			threads++
		case "physical id":
			curPhys = val
		case "core id":
			curCore = val
		case "cpu cores":
			if n, err := strconv.Atoi(val); err == nil && n > 0 {
				physCoresDeclared[curPhys] = n
			}
		case "cpu mhz", "clock":
			clean := strings.TrimSuffix(strings.ToLower(val), "mhz")
			clean = strings.TrimSpace(clean)
			if mhz, err := strconv.ParseFloat(clean, 64); err == nil && mhz > 0 {
				if mhz > maxMHz {
					maxMHz = mhz
				}
				sumMHz += mhz
				countMHz++
			}
		case "model name":
			if parsed := extractModelGHz(val); parsed > modelGHz {
				modelGHz = parsed
			}
		}
	}
	flushBlock()

	if len(uniqueCores) > 0 {
		cores = len(uniqueCores)
	} else if len(physCoresDeclared) > 0 {
		for _, c := range physCoresDeclared {
			cores += c
		}
	}
	if cores <= 0 {
		cores = threads
	}
	if threads < cores {
		threads = cores
	}

	if sysKHz, err := strconv.ParseFloat(strings.TrimSpace(sysMaxFreqKHzRaw), 64); err == nil && sysKHz > 0 {
		ghz = sysKHz / 1_000_000.0
	} else if modelGHz > 0 {
		ghz = modelGHz
	} else if maxMHz > 0 {
		avgMHz := maxMHz
		if countMHz > 0 {
			avgMHz = sumMHz / float64(countMHz)
		}
		if maxMHz > avgMHz {
			avgMHz = maxMHz
		}
		ghz = avgMHz / 1000.0
	}

	if ghz > 0 {
		ghz = math.Round(ghz*100) / 100
	}
	return cores, threads, ghz
}

func extractModelGHz(model string) float64 {
	lower := strings.ToLower(model)
	idx := strings.LastIndex(lower, "ghz")
	if idx <= 0 {
		return 0
	}
	prefix := strings.TrimSpace(lower[:idx])
	fields := strings.Fields(prefix)
	if len(fields) == 0 {
		return 0
	}
	last := strings.TrimLeft(fields[len(fields)-1], "@")
	v, err := strconv.ParseFloat(last, 64)
	if err != nil || v <= 0 || v > 20 {
		return 0
	}
	return v
}

func ParseUptime(raw string) int64 {
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return 0
	}
	sec, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || sec < 0 {
		return 0
	}
	return int64(sec)
}
