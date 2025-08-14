package memory

import (
	"taskapi/internal/domain"
	"testing"
)

func TestMemoryRepoCRUD(t *testing.T) {
	r := New()
	task := domain.Task{ID: r.NextID(), Title: "test", Status: domain.StatusTodo}
	created, err := r.Create(task)
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}

	got, err := r.Get(created.ID)
	if err != nil || got.Title != "test" {
		t.Fatalf("Get error or wrong title: %v", err)
	}

	_, err = r.Update(created.ID, func(tk *domain.Task) error {
		tk.Title = "updated"
		return nil
	})
	if err != nil {
		t.Fatalf("Update error: %v", err)
	}

	err = r.Delete(created.ID)
	if err != nil {
		t.Fatalf("Delete error: %v", err)
	}
}
