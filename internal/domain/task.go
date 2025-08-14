package domain

import (
	"errors"
	"strings"
	"time"
)

type TaskStatus string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
)

func (s TaskStatus) Valid() bool {
	switch s {
	case StatusTodo, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

type Task struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	Status    TaskStatus `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

var (
	ErrNotFound  = errors.New("task not found")
	ErrBadStatus = errors.New("invalid status")
	ErrBadTitle  = errors.New("title is required")
	ErrBadFilter = errors.New("invalid filter")
)

type CreateTaskInput struct {
	Title  string     `json:"title"`
	Status TaskStatus `json:"status"`
}

func (in *CreateTaskInput) Normalize() error {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return ErrBadTitle
	}
	if in.Status == "" {
		in.Status = StatusTodo
	}
	if !in.Status.Valid() {
		return ErrBadStatus
	}
	return nil
}

type UpdateTaskInput struct {
	Title  *string     `json:"title"`
	Status *TaskStatus `json:"status"`
}

func (in *UpdateTaskInput) Normalize() error {
	if in.Title != nil {
		t := strings.TrimSpace(*in.Title)
		if t == "" {
			return ErrBadTitle
		}
		*in.Title = t
	}
	if in.Status != nil && !(*in.Status).Valid() {
		return ErrBadStatus
	}
	return nil
}
