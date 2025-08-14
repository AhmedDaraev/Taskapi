package task

import (
	"taskapi/internal/domain"
	"taskapi/internal/logger"
	"taskapi/internal/repo/memory"
)

type Repository interface {
	NextID() int64
	Create(domain.Task) (domain.Task, error)
	Update(id int64, apply func(*domain.Task) error) (domain.Task, error)
	Delete(id int64) error
	Get(id int64) (domain.Task, error)
	List(memory.ListOpts) ([]domain.Task, error)
}

type Service struct {
	repo  Repository
	logCh chan<- logger.LogEvent
}

func NewService(r Repository, logCh chan<- logger.LogEvent) *Service {
	return &Service{repo: r, logCh: logCh}
}

func (s *Service) Create(in domain.CreateTaskInput) (domain.Task, error) {
	if err := in.Normalize(); err != nil {
		return domain.Task{}, err
	}
	t := domain.Task{ID: s.repo.NextID(), Title: in.Title, Status: in.Status}
	out, err := s.repo.Create(t)
	if err == nil {
		s.logCh <- logger.LogEvent{Source: "task_service", Action: "task_created", Data: out}
	}
	return out, err
}

func (s *Service) UpdateFull(id int64, in domain.CreateTaskInput) (domain.Task, error) {
	if err := in.Normalize(); err != nil {
		return domain.Task{}, err
	}
	return s.repo.Update(id, func(t *domain.Task) error { t.Title = in.Title; t.Status = in.Status; return nil })
}

func (s *Service) Patch(id int64, in domain.UpdateTaskInput) (domain.Task, error) {
	if err := in.Normalize(); err != nil {
		return domain.Task{}, err
	}
	return s.repo.Update(id, func(t *domain.Task) error {
		if in.Title != nil {
			t.Title = *in.Title
		}
		if in.Status != nil {
			t.Status = *in.Status
		}
		return nil
	})
}

func (s *Service) Delete(id int64) error { return s.repo.Delete(id) }

func (s *Service) Get(id int64) (domain.Task, error) { return s.repo.Get(id) }

func (s *Service) List(status *domain.TaskStatus, sortBy, order string, limit, offset int) ([]domain.Task, error) {
	opts := memory.ListOpts{Status: status, SortBy: sortBy, Order: order, Limit: limit, Offset: offset}
	return s.repo.List(opts)
}
