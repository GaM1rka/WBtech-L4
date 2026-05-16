package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
	"time"

	"wbtech-l4/task4/internal/metrics"
)

func main() {
	addr := flag.String("addr", envOrDefault("GCMON_ADDR", ":8080"), "HTTP server address")
	gcPercent := flag.Int("gc-percent", envIntOrDefault("GOGC_PERCENT", 100), "GC target percentage")
	flag.Parse()

	previous := debug.SetGCPercent(*gcPercent)
	log.Printf("gc percent set to %d, previous value was %d", *gcPercent, previous)

	mux := http.NewServeMux()
	metrics.RegisterHandlers(mux, *gcPercent)

	server := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("gc monitor listening on %s", *addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func envOrDefault(name, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}

func envIntOrDefault(name string, fallback int) int {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
