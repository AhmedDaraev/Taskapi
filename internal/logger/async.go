package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

type LogEvent struct {
	Time   time.Time   `json:"time"`
	Source string      `json:"source"`
	Action string      `json:"action"`
	Data   interface{} `json:"data,omitempty"`
}

type AsyncLogger struct {
	ch chan LogEvent
	wg sync.WaitGroup
}

func NewAsyncLogger(buf int) *AsyncLogger {
	return &AsyncLogger{ch: make(chan LogEvent, buf)}
}

func (l *AsyncLogger) Events() chan<- LogEvent { return l.ch }

func (l *AsyncLogger) Start() {
	l.wg.Add(1)
	go func() {
		defer l.wg.Done()
		enc := json.NewEncoder(os.Stdout)
		for ev := range l.ch {
			if ev.Time.IsZero() {
				ev.Time = time.Now().UTC()
			}
			if err := enc.Encode(ev); err != nil {
				fmt.Fprintf(os.Stderr, "log encode error: %v\n", err)
			}
		}
	}()
}

func (l *AsyncLogger) Stop(ctx context.Context) error {
	// закрыть канал событий и дождаться завершения воркера
	close(l.ch)
	done := make(chan struct{})
	go func() { l.wg.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
