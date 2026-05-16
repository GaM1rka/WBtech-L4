package metrics

import (
	"fmt"
	"io"
	"runtime"
	"time"
)

type Snapshot struct {
	AllocBytes          uint64
	TotalAllocBytes     uint64
	SysBytes            uint64
	HeapAllocBytes      uint64
	HeapSysBytes        uint64
	HeapIdleBytes       uint64
	HeapInuseBytes      uint64
	HeapReleasedBytes   uint64
	StackInuseBytes     uint64
	MSpanInuseBytes     uint64
	MCacheInuseBytes    uint64
	OtherSysBytes       uint64
	MallocsTotal        uint64
	FreesTotal          uint64
	LiveObjects         uint64
	GCCyclesTotal       uint32
	ForcedGCCyclesTotal uint32
	NextGCBytes         uint64
	LastGCTimeUnix      int64
	PauseTotalNs        uint64
	LastPauseNs         uint64
	GCCPUFraction       float64
	GoRoutines          int
	GoMaxProcs          int
	GCPercent           int
	Timestamp           time.Time
}

func Collect(gcPercent int) Snapshot {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)

	return Snapshot{
		AllocBytes:          stats.Alloc,
		TotalAllocBytes:     stats.TotalAlloc,
		SysBytes:            stats.Sys,
		HeapAllocBytes:      stats.HeapAlloc,
		HeapSysBytes:        stats.HeapSys,
		HeapIdleBytes:       stats.HeapIdle,
		HeapInuseBytes:      stats.HeapInuse,
		HeapReleasedBytes:   stats.HeapReleased,
		StackInuseBytes:     stats.StackInuse,
		MSpanInuseBytes:     stats.MSpanInuse,
		MCacheInuseBytes:    stats.MCacheInuse,
		OtherSysBytes:       stats.OtherSys,
		MallocsTotal:        stats.Mallocs,
		FreesTotal:          stats.Frees,
		LiveObjects:         stats.Mallocs - stats.Frees,
		GCCyclesTotal:       stats.NumGC,
		ForcedGCCyclesTotal: stats.NumForcedGC,
		NextGCBytes:         stats.NextGC,
		LastGCTimeUnix:      lastGCTimeUnix(stats.LastGC),
		PauseTotalNs:        stats.PauseTotalNs,
		LastPauseNs:         lastPause(stats),
		GCCPUFraction:       stats.GCCPUFraction,
		GoRoutines:          runtime.NumGoroutine(),
		GoMaxProcs:          runtime.GOMAXPROCS(0),
		GCPercent:           gcPercent,
		Timestamp:           time.Now().UTC(),
	}
}

func WritePrometheus(w io.Writer, snapshot Snapshot) {
	writeMetric(w, "go_mem_alloc_bytes", "Current bytes allocated and still in use.", "gauge", snapshot.AllocBytes)
	writeMetric(w, "go_mem_total_alloc_bytes", "Total bytes allocated since process start.", "counter", snapshot.TotalAllocBytes)
	writeMetric(w, "go_mem_sys_bytes", "Bytes obtained from the OS.", "gauge", snapshot.SysBytes)
	writeMetric(w, "go_mem_heap_alloc_bytes", "Heap bytes allocated and still in use.", "gauge", snapshot.HeapAllocBytes)
	writeMetric(w, "go_mem_heap_sys_bytes", "Heap bytes obtained from the OS.", "gauge", snapshot.HeapSysBytes)
	writeMetric(w, "go_mem_heap_idle_bytes", "Heap bytes waiting to be used.", "gauge", snapshot.HeapIdleBytes)
	writeMetric(w, "go_mem_heap_inuse_bytes", "Heap bytes in use.", "gauge", snapshot.HeapInuseBytes)
	writeMetric(w, "go_mem_heap_released_bytes", "Heap bytes returned to the OS.", "gauge", snapshot.HeapReleasedBytes)
	writeMetric(w, "go_mem_stack_inuse_bytes", "Stack bytes in use.", "gauge", snapshot.StackInuseBytes)
	writeMetric(w, "go_mem_mspan_inuse_bytes", "MSpan bytes in use.", "gauge", snapshot.MSpanInuseBytes)
	writeMetric(w, "go_mem_mcache_inuse_bytes", "MCache bytes in use.", "gauge", snapshot.MCacheInuseBytes)
	writeMetric(w, "go_mem_other_sys_bytes", "Other runtime bytes obtained from the OS.", "gauge", snapshot.OtherSysBytes)
	writeMetric(w, "go_mem_mallocs_total", "Total number of mallocs.", "counter", snapshot.MallocsTotal)
	writeMetric(w, "go_mem_frees_total", "Total number of frees.", "counter", snapshot.FreesTotal)
	writeMetric(w, "go_mem_live_objects", "Currently live heap objects.", "gauge", snapshot.LiveObjects)
	writeMetric(w, "go_gc_cycles_total", "Completed GC cycles.", "counter", snapshot.GCCyclesTotal)
	writeMetric(w, "go_gc_forced_cycles_total", "Completed forced GC cycles.", "counter", snapshot.ForcedGCCyclesTotal)
	writeMetric(w, "go_gc_next_bytes", "Target heap size for the next GC cycle.", "gauge", snapshot.NextGCBytes)
	writeMetric(w, "go_gc_last_time_seconds", "Unix time of the last GC cycle.", "gauge", snapshot.LastGCTimeUnix)
	writeMetric(w, "go_gc_pause_total_nanoseconds", "Total GC stop-the-world pause time.", "counter", snapshot.PauseTotalNs)
	writeMetric(w, "go_gc_last_pause_nanoseconds", "Last GC stop-the-world pause time.", "gauge", snapshot.LastPauseNs)
	writeMetric(w, "go_gc_cpu_fraction", "Fraction of CPU time used by GC since process start.", "gauge", snapshot.GCCPUFraction)
	writeMetric(w, "go_runtime_goroutines", "Current number of goroutines.", "gauge", snapshot.GoRoutines)
	writeMetric(w, "go_runtime_gomaxprocs", "Current GOMAXPROCS value.", "gauge", snapshot.GoMaxProcs)
	writeMetric(w, "go_runtime_gc_percent", "Current GOGC percentage configured via debug.SetGCPercent.", "gauge", snapshot.GCPercent)
	writeMetric(w, "go_metrics_timestamp_seconds", "Unix time when metrics were collected.", "gauge", snapshot.Timestamp.Unix())
}

func writeMetric(w io.Writer, name, help, metricType string, value any) {
	fmt.Fprintf(w, "# HELP %s %s\n", name, help)
	fmt.Fprintf(w, "# TYPE %s %s\n", name, metricType)
	fmt.Fprintf(w, "%s %v\n", name, value)
}

func lastGCTimeUnix(lastGC uint64) int64 {
	if lastGC == 0 {
		return 0
	}
	return int64(lastGC / uint64(time.Second))
}

func lastPause(stats runtime.MemStats) uint64 {
	if stats.NumGC == 0 {
		return 0
	}

	index := (stats.NumGC + 255) % 256
	return stats.PauseNs[index]
}
