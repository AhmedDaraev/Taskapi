package app

import (
	"context"
	"log"
	"net"
	"net/http"
	"time"

	"taskapi/internal/logger"
	"taskapi/internal/metrics"
	"taskapi/internal/repo/memory"
	"taskapi/internal/service/task"
	httptransport "taskapi/internal/transport/http"
)

type App struct {
	httpSrv   *http.Server
	logRunner *logger.AsyncLogger
}

func New() *App {
	logRunner := logger.NewAsyncLogger(1024)

	repo := memory.New()
	if repo == nil {
		log.Fatal("failed to create memory repository")
	}

	svc := task.NewService(repo, logRunner.Events())
	if svc == nil {
		log.Fatal("failed to create task service")
	}

	m := metrics.New()
	mux := httptransport.NewRouter(svc, logRunner.Events(), m)
	if mux == nil {
		log.Fatal("failed to create HTTP router")
	}

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &App{httpSrv: srv, logRunner: logRunner}
}

func (a *App) Run() error {
	a.logRunner.Start()

	ln, err := net.Listen("tcp", a.httpSrv.Addr)
	if err != nil {
		return err
	}

	// Логируем старт сервера стандартным логом
	log.Println("HTTP server listening on", a.httpSrv.Addr)

	// Запуск сервера
	return a.httpSrv.Serve(ln)
}

func (a *App) Shutdown(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := a.httpSrv.Shutdown(ctx); err != nil {
		return err
	}

	return a.logRunner.Stop(ctx)
}
