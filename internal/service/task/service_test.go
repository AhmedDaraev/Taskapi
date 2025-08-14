package task

import (
	"context"
	"taskapi/internal/domain"
	"taskapi/internal/logger"
	"taskapi/internal/repo/memory"
	"testing"
)

func TestServiceCreateAndGet(t *testing.T) {
	r := memory.New()
	l := logger.NewAsyncLogger(10)
	l.Start()
	defer l.Stop(context.TODO())

	s := NewService(r, l.Events())

	task, err := s.Create(domain.CreateTaskInput{Title: "test"})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}

	got, err := s.Get(task.ID)
	if err != nil || got.Title != "test" {
		t.Fatalf("Get error or wrong title: %v", err)
	}
}
