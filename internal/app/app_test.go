package app

import (
	"net/http"
	"testing"
	"time"
)

func TestAppRunAndShutdown(t *testing.T) {
	a := New()

	go func() {
		if err := a.Run(); err != nil && err != http.ErrServerClosed {
			t.Errorf("Run() error = %v", err)
		}
	}()

	time.Sleep(100 * time.Millisecond) // даём серверу стартануть

	if err := a.Shutdown(1 * time.Second); err != nil {
		t.Errorf("Shutdown() error = %v", err)
	}
}
