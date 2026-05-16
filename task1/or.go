// Package or provides a utility for combining done channels.
package or

import "sync"

// Or combines done channels into one channel.
//
// The returned channel is closed as soon as any of the input channels signals.
// If no channels are provided, Or returns nil.
func Or(channels ...<-chan interface{}) <-chan interface{} {
	switch len(channels) {
	case 0:
		return nil
	case 1:
		return channels[0]
	}

	out := make(chan interface{})
	cancel := make(chan struct{})

	var once sync.Once
	closeAll := func() {
		once.Do(func() {
			close(out)
			close(cancel)
		})
	}

	for _, ch := range channels {
		go func(done <-chan interface{}) {
			select {
			case <-done:
				closeAll()
			case <-cancel:
			}
		}(ch)
	}

	return out
}
