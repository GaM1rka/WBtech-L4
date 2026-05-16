package main

import "testing"

func TestBuildPayload(t *testing.T) {
	got := string(buildPayload(3))
	want := `{"numbers":[1,1,1]}`

	if got != want {
		t.Fatalf("unexpected payload: got %q, want %q", got, want)
	}
}
