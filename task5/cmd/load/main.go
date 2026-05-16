package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	var (
		target      string
		concurrency int
		duration    time.Duration
		payloadSize int
	)

	flags := flag.NewFlagSet("load", flag.ContinueOnError)
	flags.StringVar(&target, "url", "http://localhost:8080/sum", "target URL")
	flags.IntVar(&concurrency, "c", 16, "number of concurrent workers")
	flags.DurationVar(&duration, "duration", 10*time.Second, "load duration")
	flags.IntVar(&payloadSize, "numbers", 1000, "numbers per request")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if concurrency <= 0 {
		return fmt.Errorf("concurrency must be positive")
	}
	if duration <= 0 {
		return fmt.Errorf("duration must be positive")
	}
	if payloadSize <= 0 {
		return fmt.Errorf("numbers must be positive")
	}

	body := buildPayload(payloadSize)
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        concurrency * 2,
			MaxIdleConnsPerHost: concurrency * 2,
			IdleConnTimeout:     30 * time.Second,
		},
	}

	var ok atomic.Uint64
	var failed atomic.Uint64
	var wg sync.WaitGroup
	start := time.Now()

	for range concurrency {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				default:
				}

				if err := sendRequest(ctx, client, target, body); err != nil {
					failed.Add(1)
					continue
				}
				ok.Add(1)
			}
		}()
	}

	wg.Wait()
	elapsed := time.Since(start).Seconds()
	total := ok.Load() + failed.Load()

	fmt.Printf("duration: %.2fs\n", elapsed)
	fmt.Printf("requests: %d\n", total)
	fmt.Printf("ok: %d\n", ok.Load())
	fmt.Printf("failed: %d\n", failed.Load())
	fmt.Printf("rps: %.2f\n", float64(total)/elapsed)

	return nil
}

func sendRequest(ctx context.Context, client *http.Client, target string, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}
	return nil
}

func buildPayload(count int) []byte {
	body := bytes.NewBuffer(make([]byte, 0, count*2+16))
	body.WriteString(`{"numbers":[`)
	for i := range count {
		if i > 0 {
			body.WriteByte(',')
		}
		body.WriteByte('1')
	}
	body.WriteString(`]}`)
	return body.Bytes()
}
