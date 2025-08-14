package memory

import (
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"taskapi/internal/domain"
)

type repo struct {
	mu   sync.RWMutex
	data map[int64]domain.Task
	id   int64
}

func New() *repo { return &repo{data: make(map[int64]domain.Task)} }

func (r *repo) NextID() int64 { return atomic.AddInt64(&r.id, 1) }

func (r *repo) Create(t domain.Task) (domain.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	t.CreatedAt = now
	t.UpdatedAt = now
	r.data[t.ID] = t
	return t, nil
}

func (r *repo) Update(id int64, apply func(*domain.Task) error) (domain.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.data[id]
	if !ok {
		return domain.Task{}, domain.ErrNotFound
	}
	if err := apply(&t); err != nil {
		return domain.Task{}, err
	}
	t.UpdatedAt = time.Now().UTC()
	r.data[id] = t
	return t, nil
}

func (r *repo) Delete(id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.data, id)
	return nil
}

func (r *repo) Get(id int64) (domain.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.data[id]
	if !ok {
		return domain.Task{}, domain.ErrNotFound
	}
	return t, nil
}

type ListOpts struct {
	Status *domain.TaskStatus
	SortBy string // id|created_at|updated_at
	Order  string // asc|desc
	Limit  int
	Offset int
}

func (r *repo) List(opts ListOpts) ([]domain.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Task, 0, len(r.data))
	for _, t := range r.data {
		if opts.Status != nil && t.Status != *opts.Status {
			continue
		}
		out = append(out, t)
	}
	less := func(i, j int) bool { return out[i].ID < out[j].ID }
	switch opts.SortBy {
	case "created_at":
		less = func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) }
	case "updated_at":
		less = func(i, j int) bool { return out[i].UpdatedAt.Before(out[j].UpdatedAt) }
	default:
		less = func(i, j int) bool { return out[i].ID < out[j].ID }
	}
	sort.Slice(out, less)
	if opts.Order == "desc" {
		for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
			out[i], out[j] = out[j], out[i]
		}
	}
	// пагинация
	start := opts.Offset
	if start < 0 {
		start = 0
	}
	if start > len(out) {
		return []domain.Task{}, nil
	}
	end := len(out)
	if opts.Limit > 0 && start+opts.Limit < end {
		end = start + opts.Limit
	}
	return out[start:end], nil
}

// Интерфейс для сервиса
type Repository interface {
	NextID() int64
	Create(domain.Task) (domain.Task, error)
	Update(id int64, apply func(*domain.Task) error) (domain.Task, error)
	Delete(id int64) error
	Get(id int64) (domain.Task, error)
	List(ListOpts) ([]domain.Task, error)
}
