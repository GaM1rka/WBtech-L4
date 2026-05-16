package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"wbtech-l4/task3/internal/calendar"
	"wbtech-l4/task3/internal/httpapi"
	"wbtech-l4/task3/internal/logger"
	"wbtech-l4/task3/internal/worker"
)

func main() {
	addr := flag.String("addr", envOrDefault("CALENDAR_ADDR", ":8080"), "HTTP server address")
	archiveEvery := flag.Duration("archive-every", envDurationOrDefault("ARCHIVE_EVERY", time.Minute), "archive worker interval")
	archiveOlderThan := flag.Duration("archive-older-than", envDurationOrDefault("ARCHIVE_OLDER_THAN", 24*time.Hour), "move events older than this duration to archive")
	flag.Parse()

	asyncLogger := logger.NewAsync(log.New(os.Stdout, "", log.LstdFlags), 256)
	defer asyncLogger.Close()
	go asyncLogger.Run()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store := calendar.NewMemoryStore()
	service := calendar.NewService(store)
	reminders := worker.NewReminderWorker(256, asyncLogger)
	archiver := worker.NewArchiver(service, asyncLogger)

	go reminders.Run(ctx)
	go archiver.Run(ctx, *archiveEvery, *archiveOlderThan)

	router := httpapi.NewRouterWithReminder(service, asyncLogger, reminders)
	server := &http.Server{
		Addr:              *addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			asyncLogger.Log("server shutdown failed: " + err.Error())
		}
	}()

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

func envDurationOrDefault(name string, fallback time.Duration) time.Duration {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return duration
}
