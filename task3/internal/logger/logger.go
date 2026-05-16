package logger

import (
	"log"
	"sync"
)

type Async struct {
	out    *log.Logger
	events chan string
	once   sync.Once
}

func NewAsync(out *log.Logger, buffer int) *Async {
	if buffer <= 0 {
		buffer = 1
	}
	return &Async{
		out:    out,
		events: make(chan string, buffer),
	}
}

func (l *Async) Log(message string) {
	select {
	case l.events <- message:
	default:
	}
}

func (l *Async) Run() {
	for message := range l.events {
		l.out.Println(message)
	}
}

func (l *Async) Close() {
	l.once.Do(func() {
		close(l.events)
	})
}
