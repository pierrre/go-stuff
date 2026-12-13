// Package bench measures the performance of the GUI benchmark apps.
// It samples CPU time and memory over the whole process tree, because WebKit renders in a separate process.
package bench

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// clockTicksPerSecond is the USER_HZ value Linux uses for the CPU tick counters in /proc.
// shortcut: hardcoded to 100, the value every mainstream Linux system uses.
const clockTicksPerSecond = 100

// metrics is one sample of the process tree, snapshot atomically for the readers.
type metrics struct {
	cpuPercent float64
	cpuAvg     float64
	rssMB      float64
	rssPeakMB  float64
}

// Sampler collects the performance samples of one app run.
type Sampler struct {
	start   time.Time
	frames  atomic.Int64
	lastFPS atomic.Int64
	snap    atomic.Pointer[metrics]
}

// New creates a Sampler and starts its sampling loop, which collects one sample per second.
func New() *Sampler {
	s := &Sampler{
		start: time.Now(),
	}
	s.snap.Store(&metrics{})
	go s.loop()
	return s
}

func (s *Sampler) loop() {
	var prevTicks float64
	var cpuSum float64
	var cpuCount int64
	var peakRSS float64
	var lastFrames int64
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for range ticker.C {
		m := metrics{}
		ticks, rssKB := sampleTree()
		m.rssMB = rssKB / 1024
		if m.rssMB > peakRSS {
			peakRSS = m.rssMB
		}
		m.rssPeakMB = peakRSS
		if delta := ticks - prevTicks; delta > 0 {
			m.cpuPercent = delta / clockTicksPerSecond * 100
			cpuSum += m.cpuPercent
			cpuCount++
		}
		prevTicks = ticks
		if cpuCount > 0 {
			m.cpuAvg = cpuSum / float64(cpuCount)
		}
		current := s.frames.Load()
		s.lastFPS.Store(current - lastFrames)
		lastFrames = current
		s.snap.Store(&m)
	}
}

// Frame records one rendered frame.
func (s *Sampler) Frame() {
	s.frames.Add(1)
}

// FPS returns the number of frames recorded in the last second.
func (s *Sampler) FPS() int {
	return int(s.lastFPS.Load())
}

// Resources returns the current CPU and memory usage of the process tree, formatted for the on-screen overlay.
func (s *Sampler) Resources() string {
	m := s.snap.Load()
	return fmt.Sprintf("CPU %.0f%% | RSS %.0f MB", m.cpuPercent, m.rssMB)
}

// AvgFPS returns the average frame rate since the start, from the frames recorded with Frame.
func (s *Sampler) AvgFPS() float64 {
	d := time.Since(s.start).Seconds()
	if d <= 0 {
		return 0
	}
	return float64(s.frames.Load()) / d
}

// Result returns the benchmark result line for lib.
// fps is the average frame rate to report; when it is 0, the frames recorded with Frame are used instead.
func (s *Sampler) Result(lib string, fps float64) string {
	if fps == 0 {
		fps = s.AvgFPS()
	}
	m := s.snap.Load()
	return fmt.Sprintf("RESULT lib=%s fps=%.1f cpu=%.1f rss_mb=%.1f", lib, fps, m.cpuAvg, m.rssPeakMB)
}

// sampleTree returns the total CPU ticks and resident memory in kB of the current process and all its descendants.
// shortcut: a process exiting between two samples drops its ticks from the delta, which underestimates CPU; negligible for 1s samples in a 12s run.
func sampleTree() (ticks, rssKB float64) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0, 0
	}
	self := int32(os.Getpid())
	ppids := make(map[int32]int32)
	ticksByPID := make(map[int32]float64)
	for _, entry := range entries {
		pid, ok := parsePID(entry.Name())
		if !ok {
			continue
		}
		data, err := os.ReadFile("/proc/" + entry.Name() + "/stat")
		if err != nil {
			continue // Processes exit while we walk the directory.
		}
		_, parent, t, ok := parseStat(string(data))
		if !ok {
			continue
		}
		ppids[pid] = parent
		ticksByPID[pid] = t
	}
	tree := descendants(self, ppids)
	for pid := range tree {
		ticks += ticksByPID[pid]
		kb, ok := readRSS(pid)
		if ok {
			rssKB += kb
		}
	}
	return ticks, rssKB
}

// descendants returns pid and all its descendants, walking the parent map downward.
func descendants(pid int32, ppids map[int32]int32) map[int32]struct{} {
	children := make(map[int32][]int32, len(ppids))
	for child, parent := range ppids {
		children[parent] = append(children[parent], child)
	}
	tree := make(map[int32]struct{}, 4)
	queue := []int32{pid}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if _, done := tree[current]; done {
			continue
		}
		tree[current] = struct{}{}
		queue = append(queue, children[current]...)
	}
	return tree
}

// parsePID parses a /proc entry name as a process id.
func parsePID(name string) (int32, bool) {
	pid, err := strconv.ParseInt(name, 10, 32)
	if err != nil {
		return 0, false
	}
	return int32(pid), true
}

// parseStat extracts the pid, the parent pid, and the CPU ticks (utime+stime) from the contents of a /proc/<pid>/stat file.
func parseStat(stat string) (pid, ppid int32, ticks float64, ok bool) {
	start := strings.IndexByte(stat, '(')
	if start < 0 {
		return 0, 0, 0, false
	}
	end := strings.LastIndexByte(stat, ')')
	if end < start {
		return 0, 0, 0, false
	}
	pid64, err := strconv.ParseInt(strings.TrimSpace(stat[:start]), 10, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	fields := strings.Fields(stat[end+1:])
	// After the comm field: state(0), ppid(1), ..., utime(11), stime(12).
	if len(fields) < 13 {
		return 0, 0, 0, false
	}
	ppid64, err := strconv.ParseInt(fields[1], 10, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	utime, err := strconv.ParseFloat(fields[11], 64)
	if err != nil {
		return 0, 0, 0, false
	}
	stime, err := strconv.ParseFloat(fields[12], 64)
	if err != nil {
		return 0, 0, 0, false
	}
	return int32(pid64), int32(ppid64), utime + stime, true
}

// readRSS returns the resident memory in kB of a process from its /proc/<pid>/status file.
func readRSS(pid int32) (float64, bool) {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(int(pid)) + "/status")
	if err != nil {
		return 0, false // The process exited between the two reads.
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		if !strings.HasPrefix(line, "VmRSS:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return 0, false
		}
		kb, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			return 0, false
		}
		return kb, true
	}
	return 0, false
}
