package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWritePrometheus(t *testing.T) {
	snapshot := Snapshot{
		AllocBytes:          10,
		TotalAllocBytes:     20,
		SysBytes:            30,
		HeapAllocBytes:      40,
		HeapSysBytes:        50,
		HeapIdleBytes:       60,
		HeapInuseBytes:      70,
		HeapReleasedBytes:   80,
		StackInuseBytes:     90,
		MSpanInuseBytes:     100,
		MCacheInuseBytes:    110,
		OtherSysBytes:       120,
		MallocsTotal:        130,
		FreesTotal:          40,
		LiveObjects:         90,
		GCCyclesTotal:       3,
		ForcedGCCyclesTotal: 1,
		NextGCBytes:         200,
		LastGCTimeUnix:      1710000000,
		PauseTotalNs:        300,
		LastPauseNs:         12,
		GCCPUFraction:       0.01,
		GoRoutines:          4,
		GoMaxProcs:          8,
		GCPercent:           100,
		Timestamp:           time.Unix(1710000100, 0),
	}

	var out strings.Builder
	WritePrometheus(&out, snapshot)

	got := out.String()
	checks := []string{
		"# HELP go_mem_alloc_bytes Current bytes allocated and still in use.",
		"# TYPE go_gc_cycles_total counter",
		"go_mem_mallocs_total 130",
		"go_mem_live_objects 90",
		"go_gc_last_time_seconds 1710000000",
		"go_runtime_gc_percent 100",
	}
	for _, check := range checks {
		if !strings.Contains(got, check) {
			t.Fatalf("expected output to contain %q\nfull output:\n%s", check, got)
		}
	}
}

func TestMetricsHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()

	NewHandler(100).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if contentType := rec.Header().Get("Content-Type"); !strings.Contains(contentType, "text/plain") {
		t.Fatalf("unexpected content type: %q", contentType)
	}
	if !strings.Contains(rec.Body.String(), "go_gc_cycles_total") {
		t.Fatalf("expected gc metric in response, got:\n%s", rec.Body.String())
	}
}

func TestLastGCTimeUnix(t *testing.T) {
	if got := lastGCTimeUnix(0); got != 0 {
		t.Fatalf("expected zero, got %d", got)
	}

	lastGC := uint64(1710000000 * time.Second)
	if got := lastGCTimeUnix(lastGC); got != 1710000000 {
		t.Fatalf("unexpected unix time: %d", got)
	}
}
