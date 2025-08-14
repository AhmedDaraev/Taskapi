package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"taskapi/internal/app"
)

func main() {
	a := app.New()

	go func() {
		if err := a.Run(); err != nil {
			log.Printf("http server stopped: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	if err := a.Shutdown(10 * time.Second); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
