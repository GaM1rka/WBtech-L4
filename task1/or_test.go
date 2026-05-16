package or

import (
	"fmt"
	"testing"
	"time"
)

func sig(after time.Duration) <-chan interface{} {
	c := make(chan interface{})
	go func() {
		defer close(c)
		time.Sleep(after)
	}()
	return c
}

func TestOrClosesWhenFirstChannelCloses(t *testing.T) {
	start := time.Now()

	<-Or(
		sig(50*time.Millisecond),
		sig(10*time.Millisecond),
		sig(100*time.Millisecond),
	)

	elapsed := time.Since(start)
	if elapsed >= 40*time.Millisecond {
		t.Fatalf("Or closed too late: elapsed=%v", elapsed)
	}
}

func TestOrReturnsNilWithoutChannels(t *testing.T) {
	if got := Or(); got != nil {
		t.Fatalf("Or() = %v, want nil", got)
	}
}

func TestOrReturnsSingleChannel(t *testing.T) {
	ch := make(chan interface{})

	if got := Or(ch); got != ch {
		t.Fatal("Or must return the original channel when only one channel is provided")
	}
}

func TestOrClosesAfterDoneChannelCloses(t *testing.T) {
	ch := make(chan interface{})

	done := Or(sig(time.Hour), ch)
	close(ch)

	select {
	case <-done:
	case <-time.After(50 * time.Millisecond):
		t.Fatal("Or did not close after the done channel was closed")
	}
}

func ExampleOr() {
	start := time.Now()

	<-Or(
		sig(2*time.Hour),
		sig(5*time.Minute),
		sig(10*time.Millisecond),
		sig(1*time.Hour),
		sig(1*time.Minute),
	)

	fmt.Println(time.Since(start) >= 10*time.Millisecond)
	// Output: true
}
