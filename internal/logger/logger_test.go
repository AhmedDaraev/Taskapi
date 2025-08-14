package logger

import (
	"context"
	"testing"
	"time"
)

func TestAsyncLoggerWritesEvent(t *testing.T) {
	l := NewAsyncLogger(10)
	l.Start()

	l.Events() <- LogEvent{Source: "test", Action: "action"}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := l.Stop(ctx); err != nil {
		t.Fatalf("Stop() error = %v", err)
	}
}
