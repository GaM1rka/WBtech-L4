package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"wbtech-l4/task3/internal/calendar"
	"wbtech-l4/task3/internal/httpapi"
	"wbtech-l4/task3/internal/logger"
)

func main() {
	addr := flag.String("addr", envOrDefault("CALENDAR_ADDR", ":8080"), "HTTP server address")
	flag.Parse()

	asyncLogger := logger.NewAsync(log.New(os.Stdout, "", log.LstdFlags), 256)
	defer asyncLogger.Close()
	go asyncLogger.Run()

	store := calendar.NewMemoryStore()
	service := calendar.NewService(store)

	router := httpapi.NewRouter(service, asyncLogger)
	server := &http.Server{
		Addr:              *addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	asyncLogger.Log("server starting on " + *addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		asyncLogger.Log("server stopped with error: " + err.Error())
		os.Exit(1)
	}
}

func envOrDefault(name, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}
