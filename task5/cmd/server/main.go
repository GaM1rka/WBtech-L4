package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"wbtech-l4/task5/internal/api"
)

func main() {
	addr := flag.String("addr", envOrDefault("SUM_API_ADDR", ":8080"), "HTTP server address")
	flag.Parse()

	mux := http.NewServeMux()
	api.RegisterRoutes(mux)

	server := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("sum api listening on %s", *addr)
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
