package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type options struct {
	IgnoreCase bool `json:"ignore_case"`
	Invert     bool `json:"invert"`
	Fixed      bool `json:"fixed"`
	Number     bool `json:"number"`
}

type line struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
}

type grepRequest struct {
	Pattern string  `json:"pattern"`
	Options options `json:"options"`
	Lines   []line  `json:"lines"`
}

type grepResponse struct {
	Matches []line `json:"matches,omitempty"`
	Error   string `json:"error,omitempty"`
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	flags := flag.NewFlagSet("mygrep", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var opts options
	var serveAddr string
	var nodesRaw string
	var quorum int
	var timeout time.Duration

	flags.BoolVar(&opts.IgnoreCase, "i", false, "ignore case")
	flags.BoolVar(&opts.Invert, "v", false, "select non-matching lines")
	flags.BoolVar(&opts.Fixed, "F", false, "use a fixed string instead of a regexp")
	flags.BoolVar(&opts.Number, "n", false, "print line numbers")
	flags.StringVar(&serveAddr, "serve", "", "start worker server on address")
	flags.StringVar(&nodesRaw, "nodes", "", "comma-separated worker URLs")
	flags.IntVar(&quorum, "quorum", 0, "successful workers required")
	flags.DurationVar(&timeout, "timeout", 5*time.Second, "distributed request timeout")

	if err := flags.Parse(args); err != nil {
		return err
	}

	if serveAddr != "" {
		return serve(serveAddr)
	}

	if flags.NArg() < 1 {
		return errors.New("usage: mygrep [flags] pattern [file...]")
	}

	pattern := flags.Arg(0)
	lines, err := readLines(stdin, flags.Args()[1:])
	if err != nil {
		return err
	}

	var matches []line
	if nodesRaw == "" {
		matches, err = grepLines(pattern, lines, opts)
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		matches, err = distributedGrep(ctx, splitNodes(nodesRaw), quorum, pattern, lines, opts, http.DefaultClient)
	}
	if err != nil {
		return err
	}

	return writeMatches(stdout, matches, opts)
}

func readLines(stdin io.Reader, files []string) ([]line, error) {
	if len(files) == 0 {
		return scanLines(stdin)
	}

	var all []line
	for _, name := range files {
		file, err := os.Open(name)
		if err != nil {
			return nil, err
		}
		lines, scanErr := scanLines(file)
		closeErr := file.Close()
		if scanErr != nil {
			return nil, scanErr
		}
		if closeErr != nil {
			return nil, closeErr
		}
		all = append(all, lines...)
	}
	for i := range all {
		all[i].Number = i + 1
	}
	return all, nil
}

func scanLines(r io.Reader) ([]line, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var lines []line
	for scanner.Scan() {
		lines = append(lines, line{Number: len(lines) + 1, Text: scanner.Text()})
	}
	return lines, scanner.Err()
}

func grepLines(pattern string, lines []line, opts options) ([]line, error) {
	matches := make([]line, 0)
	matcher, err := newMatcher(pattern, opts)
	if err != nil {
		return nil, err
	}

	for _, ln := range lines {
		ok := matcher(ln.Text)
		if opts.Invert {
			ok = !ok
		}
		if ok {
			matches = append(matches, ln)
		}
	}
	return matches, nil
}

func newMatcher(pattern string, opts options) (func(string) bool, error) {
	if opts.IgnoreCase {
		pattern = strings.ToLower(pattern)
	}
	if opts.Fixed {
		return func(s string) bool {
			if opts.IgnoreCase {
				s = strings.ToLower(s)
			}
			return strings.Contains(s, pattern)
		}, nil
	}

	if opts.IgnoreCase {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return re.MatchString, nil
}

func writeMatches(w io.Writer, matches []line, opts options) error {
	for _, match := range matches {
		if opts.Number {
			if _, err := fmt.Fprintf(w, "%d:%s\n", match.Number, match.Text); err != nil {
				return err
			}
			continue
		}
		if _, err := fmt.Fprintln(w, match.Text); err != nil {
			return err
		}
	}
	return nil
}

func serve(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/grep", grepHandler)
	server := &http.Server{Addr: addr, Handler: mux}
	return server.ListenAndServe()
}

func grepHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req grepRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	matches, err := grepLines(req.Pattern, req.Lines, req.Options)
	resp := grepResponse{Matches: matches}
	if err != nil {
		resp.Error = err.Error()
	}

	w.Header().Set("Content-Type", "application/json")
	status := http.StatusOK
	if err != nil {
		status = http.StatusBadRequest
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

func splitNodes(raw string) []string {
	parts := strings.Split(raw, ",")
	nodes := make([]string, 0, len(parts))
	for _, part := range parts {
		node := strings.TrimSpace(part)
		if node == "" {
			continue
		}
		if !strings.HasPrefix(node, "http://") && !strings.HasPrefix(node, "https://") {
			node = "http://" + node
		}
		nodes = append(nodes, strings.TrimRight(node, "/"))
	}
	return nodes
}

func distributedGrep(
	ctx context.Context,
	nodes []string,
	quorum int,
	pattern string,
	lines []line,
	opts options,
	client *http.Client,
) ([]line, error) {
	if len(nodes) == 0 {
		return nil, errors.New("distributed mode requires at least one node")
	}
	if quorum == 0 {
		quorum = len(nodes)/2 + 1
	}
	if quorum < 1 || quorum > len(nodes) {
		return nil, fmt.Errorf("quorum must be between 1 and %d", len(nodes))
	}

	shards := shardLines(lines, len(nodes))
	results := make(chan grepResponse, len(nodes))

	var wg sync.WaitGroup
	for i, node := range nodes {
		wg.Add(1)
		go func(node string, shard []line) {
			defer wg.Done()
			resp, err := requestWorker(ctx, client, node, grepRequest{
				Pattern: pattern,
				Options: opts,
				Lines:   shard,
			})
			if err != nil {
				results <- grepResponse{Error: err.Error()}
				return
			}
			results <- resp
		}(node, shards[i])
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	successes := 0
	var matches []line
	var failures []string

	for resp := range results {
		if resp.Error != "" {
			failures = append(failures, resp.Error)
			continue
		}
		successes++
		matches = append(matches, resp.Matches...)
	}

	if successes < quorum {
		return nil, fmt.Errorf("quorum was not reached: got %d/%d successful workers (%s)", successes, quorum, strings.Join(failures, "; "))
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Number < matches[j].Number
	})
	return matches, nil
}

func shardLines(lines []line, count int) [][]line {
	shards := make([][]line, count)
	for i, ln := range lines {
		shard := i % count
		shards[shard] = append(shards[shard], ln)
	}
	return shards
}

func requestWorker(ctx context.Context, client *http.Client, node string, req grepRequest) (grepResponse, error) {
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(req); err != nil {
		return grepResponse{}, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, node+"/grep", &body)
	if err != nil {
		return grepResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := client.Do(httpReq)
	if err != nil {
		return grepResponse{}, err
	}
	defer httpResp.Body.Close()

	var resp grepResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return grepResponse{}, err
	}
	if httpResp.StatusCode != http.StatusOK && resp.Error == "" {
		resp.Error = httpResp.Status
	}
	return resp, nil
}
