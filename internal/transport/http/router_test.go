package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"taskapi/internal/domain"
	"taskapi/internal/logger"
	"taskapi/internal/metrics"
	"taskapi/internal/repo/memory"
	"taskapi/internal/service/task"
)

func TestRouterCRUD(t *testing.T) {
	r := memory.New()
	l := logger.NewAsyncLogger(10)
	l.Start()
	defer l.Stop(context.Background())

	s := task.NewService(r, l.Events())
	m := metrics.New()
	router := NewRouter(s, l.Events(), m)

	// Create
	body, _ := json.Marshal(domain.CreateTaskInput{Title: "test"})
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /tasks got %d", w.Code)
	}

	// List
	req = httptest.NewRequest(http.MethodGet, "/tasks", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /tasks got %d", w.Code)
	}
}
