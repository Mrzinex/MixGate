//go:build linux

package telemetry

import (
	"bufio"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type Collector struct {
	mu           sync.Mutex
	prevCPUIdle  uint64
	prevCPUTotal uint64
	prevNetRx    uint64
	prevNetTx    uint64
	prevSampleAt time.Time
}

func NewCollector() *Collector {
	return &Collector{}
}

func (c *Collector) Sample() Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	cores, threads, ghz := readCPUTopology()
	ramUsed, ramTotal, ramPct, swapUsed, swapTotal, swapPct := readMemAndSwap()
	diskUsed, diskTotal, diskFree, diskPct := readDiskStats("/")

	snap := Snapshot{
		CPUUsage:       c.readCPU(),
		CPUCores:       cores,
		CPUThreads:     threads,
		CPUGHz:         ghz,
		RAMUsage:       ramPct,
		RAMUsedBytes:   ramUsed,
		RAMTotalBytes:  ramTotal,
		SwapUsage:      swapPct,
		SwapUsedBytes:  swapUsed,
		SwapTotalBytes: swapTotal,
		DiskUsage:      diskPct,
		DiskUsedBytes:  diskUsed,
		DiskTotalBytes: diskTotal,
		DiskFreeBytes:  diskFree,
		UptimeSec:      readUptimeSec(),
		TCPConnections: readProcNetTCPCount("/proc/net/tcp") + readProcNetTCPCount("/proc/net/tcp6"),
		UDPConnections: readProcNetUDPCount("/proc/net/udp") + readProcNetUDPCount("/proc/net/udp6"),
	}

	rx, tx := readNetBytes()
	if !c.prevSampleAt.IsZero() {
		dt := now.Sub(c.prevSampleAt).Seconds()
		if dt > 0 {
			if rx >= c.prevNetRx {
				snap.NetRxRate = int64(float64(rx-c.prevNetRx) / dt)
			}
			if tx >= c.prevNetTx {
				snap.NetTxRate = int64(float64(tx-c.prevNetTx) / dt)
			}
		}
	}
	c.prevNetRx = rx
	c.prevNetTx = tx
	c.prevSampleAt = now
	return snap
}

func (c *Collector) readCPU() float64 {
	raw, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0
	}
	idle, total, ok := ParseCPUStat(string(raw))
	if !ok {
		return 0
	}
	if c.prevCPUTotal == 0 {
		c.prevCPUTotal = total
		c.prevCPUIdle = idle
		return 0
	}
	if total < c.prevCPUTotal || idle < c.prevCPUIdle {
		c.prevCPUTotal = total
		c.prevCPUIdle = idle
		return 0
	}
	deltaTotal := total - c.prevCPUTotal
	deltaIdle := idle - c.prevCPUIdle
	c.prevCPUTotal = total
	c.prevCPUIdle = idle
	if deltaTotal == 0 || deltaIdle >= deltaTotal {
		return 0
	}
	return float64(deltaTotal-deltaIdle) / float64(deltaTotal) * 100.0
}

func readCPUTopology() (int, int, float64) {
	raw, err := os.ReadFile("/proc/cpuinfo")
	maxFreqRaw, _ := os.ReadFile("/sys/devices/system/cpu/cpu0/cpufreq/cpuinfo_max_freq")
	if len(maxFreqRaw) == 0 {
		maxFreqRaw, _ = os.ReadFile("/sys/devices/system/cpu/cpu0/cpufreq/scaling_cur_freq")
	}
	if err != nil {
		n := runtime.NumCPU()
		return n, n, 0
	}
	cores, threads, ghz := ParseCPUInfo(string(raw), string(maxFreqRaw))
	if threads <= 0 {
		threads = runtime.NumCPU()
	}
	if cores <= 0 {
		cores = threads
	}
	return cores, threads, ghz
}

func readMemAndSwap() (int64, int64, float64, int64, int64, float64) {
	raw, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, 0, 0, 0, 0
	}
	return ParseMemInfo(string(raw))
}

func readDiskStats(path string) (used int64, total int64, free int64, pct float64) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0, 0, 0
	}
	bsize := uint64(st.Bsize)
	if st.Frsize > 0 {
		bsize = uint64(st.Frsize)
	}
	totalU := st.Blocks * bsize
	freeU := st.Bavail * bsize
	if totalU == 0 {
		return 0, 0, 0, 0
	}
	var usedU uint64
	if totalU > freeU {
		usedU = totalU - freeU
	}
	total = int64(totalU)
	free = int64(freeU)
	used = int64(usedU)
	pct = float64(usedU) / float64(totalU) * 100.0
	return used, total, free, pct
}

func readNetBytes() (uint64, uint64) {
	f, err := os.Open("/proc/net/dev")
	if err != nil {
		return 0, 0
	}
	defer f.Close()

	var totalRx, totalTx uint64
	scanner := bufio.NewScanner(f)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		if lineNo <= 2 {
			continue
		}
		line := strings.TrimSpace(scanner.Text())
		iface, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		iface = strings.TrimSpace(iface)
		if iface == "lo" {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) < 10 {
			continue
		}
		rx, _ := strconv.ParseUint(fields[0], 10, 64)
		tx, _ := strconv.ParseUint(fields[8], 10, 64)
		totalRx += rx
		totalTx += tx
	}
	return totalRx, totalTx
}

func readUptimeSec() int64 {
	raw, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	return ParseUptime(string(raw))
}

func readProcNetTCPCount(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	count := 0
	scanner := bufio.NewScanner(f)
	first := true
	for scanner.Scan() {
		if first {
			first = false
			continue
		}
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			continue
		}
		if strings.EqualFold(fields[3], "01") {
			count++
		}
	}
	return count
}

func readProcNetUDPCount(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	count := 0
	scanner := bufio.NewScanner(f)
	first := true
	for scanner.Scan() {
		if first {
			first = false
			continue
		}
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			continue
		}
		count++
	}
	return count
}
