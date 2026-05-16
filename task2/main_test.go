package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestLocalGrepMatchesOriginalGrep(t *testing.T) {
	if _, err := exec.LookPath("grep"); err != nil {
		t.Skip("original grep is not installed")
	}

	input := strings.Join([]string{
		"go is good",
		"rust is good too",
		"goroutines and channels",
		"plain text",
	}, "\n") + "\n"

	cmd := exec.Command("grep", "-n", "go")
	cmd.Stdin = strings.NewReader(input)
	want, err := cmd.Output()
	if err != nil {
		t.Fatalf("original grep failed: %v", err)
	}

	var got bytes.Buffer
	err = run([]string{"-n", "go"}, strings.NewReader(input), &got)
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}

	if got.String() != string(want) {
		t.Fatalf("mygrep output differs from grep\nwant:\n%q\ngot:\n%q", string(want), got.String())
	}
}

func TestDistributedGrepWithQuorum(t *testing.T) {
	nodes := []string{"http://node-1", "http://node-2", "http://node-3"}
	client := &http.Client{Transport: handlerTransport{handler: http.HandlerFunc(grepHandler)}}

	input := strings.Join([]string{
		"go first",
		"skip",
		"go second",
		"another skip",
		"go third",
	}, "\n") + "\n"

	lines, err := scanLines(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	matches, err := distributedGrep(ctx, nodes, 3, "go", lines, options{}, client)
	if err != nil {
		t.Fatalf("distributedGrep failed: %v", err)
	}

	var got bytes.Buffer
	if err := writeMatches(&got, matches, options{Number: true}); err != nil {
		t.Fatal(err)
	}

	want := "1:go first\n3:go second\n5:go third\n"
	if got.String() != want {
		t.Fatalf("unexpected distributed output\nwant %q\ngot  %q", want, got.String())
	}
}

func TestDistributedGrepFailsWithoutQuorum(t *testing.T) {
	client := &http.Client{Transport: handlerTransport{
		handler:      http.HandlerFunc(grepHandler),
		failingHosts: map[string]bool{"down-node": true},
	}}

	lines, err := scanLines(strings.NewReader("go\n"))
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	_, err = distributedGrep(ctx, []string{"http://node-1", "http://down-node"}, 2, "go", lines, options{}, client)
	if err == nil {
		t.Fatal("expected quorum error")
	}
}

func TestRunSupportsFixedIgnoreCaseInvert(t *testing.T) {
	input := "Alpha\nbeta\nalphabet\n"

	var got bytes.Buffer
	err := run([]string{"-F", "-i", "-v", "ALPHA"}, strings.NewReader(input), &got)
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}

	if got.String() != "beta\n" {
		t.Fatalf("unexpected output: %q", got.String())
	}
}

type handlerTransport struct {
	handler      http.Handler
	failingHosts map[string]bool
}

func (t handlerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.failingHosts[req.URL.Host] {
		return nil, &url.Error{Op: "Post", URL: req.URL.String(), Err: io.ErrUnexpectedEOF}
	}

	recorder := httptest.NewRecorder()
	t.handler.ServeHTTP(recorder, req)
	return recorder.Result(), nil
}
