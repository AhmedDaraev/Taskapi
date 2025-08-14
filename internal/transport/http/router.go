package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"taskapi/internal/domain"
	"taskapi/internal/logger"
	"taskapi/internal/metrics"
)

type router struct {
	mux *http.ServeMux
	svc interface { // минимальный интерфейс сервиса
		Create(domain.CreateTaskInput) (domain.Task, error)
		UpdateFull(int64, domain.CreateTaskInput) (domain.Task, error)
		Patch(int64, domain.UpdateTaskInput) (domain.Task, error)
		Delete(int64) error
		Get(int64) (domain.Task, error)
		List(*domain.TaskStatus, string, string, int, int) ([]domain.Task, error)
	}
	logCh chan<- logger.LogEvent
	m     *metrics.Metrics
}

func NewRouter(svc interface {
	Create(domain.CreateTaskInput) (domain.Task, error)
	UpdateFull(int64, domain.CreateTaskInput) (domain.Task, error)
	Patch(int64, domain.UpdateTaskInput) (domain.Task, error)
	Delete(int64) error
	Get(int64) (domain.Task, error)
	List(*domain.TaskStatus, string, string, int, int) ([]domain.Task, error)
}, logCh chan<- logger.LogEvent, m *metrics.Metrics) *http.ServeMux {
	r := &router{mux: http.NewServeMux(), svc: svc, logCh: logCh, m: m}
	r.register()
	return r.mux
}

func (r *router) register() {
	r.mux.HandleFunc("GET /tasks", r.handleListTasks)
	r.mux.HandleFunc("GET /tasks/", r.handleGetTask)
	r.mux.HandleFunc("POST /tasks", r.handleCreateTask)
	r.mux.HandleFunc("PUT /tasks/", r.handlePutTask)
	r.mux.HandleFunc("PATCH /tasks/", r.handlePatchTask)
	r.mux.HandleFunc("DELETE /tasks/", r.handleDeleteTask)

	// health & metrics
	r.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	r.mux.Handle("/metrics", r.m.Handler())
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func parseID(path string) (int64, error) {
	idStr := strings.TrimPrefix(path, "/tasks/")
	return strconv.ParseInt(idStr, 10, 64)
}

func (r *router) handleCreateTask(w http.ResponseWriter, req *http.Request) {
	var in domain.CreateTaskInput
	if err := json.NewDecoder(req.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	out, err := r.svc.Create(in)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	r.m.IncTasksCreate()
	writeJSON(w, http.StatusCreated, out)
}

func (r *router) handlePutTask(w http.ResponseWriter, req *http.Request) {
	id, err := parseID(req.URL.Path)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	var in domain.CreateTaskInput
	if err := json.NewDecoder(req.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	out, err := r.svc.UpdateFull(id, in)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, domain.ErrNotFound) {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (r *router) handlePatchTask(w http.ResponseWriter, req *http.Request) {
	id, err := parseID(req.URL.Path)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	var in domain.UpdateTaskInput
	if err := json.NewDecoder(req.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	out, err := r.svc.Patch(id, in)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, domain.ErrNotFound) {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (r *router) handleDeleteTask(w http.ResponseWriter, req *http.Request) {
	id, err := parseID(req.URL.Path)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	if err := r.svc.Delete(id); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (r *router) handleGetTask(w http.ResponseWriter, req *http.Request) {
	id, err := parseID(req.URL.Path)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	t, err := r.svc.Get(id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (r *router) handleListTasks(w http.ResponseWriter, req *http.Request) {
	q := req.URL.Query()
	var filter *domain.TaskStatus
	if v := q.Get("status"); v != "" {
		s := domain.TaskStatus(v)
		if !s.Valid() {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": domain.ErrBadFilter.Error()})
			return
		}
		filter = &s
	}
	sortBy := q.Get("sort_by")
	if sortBy == "" {
		sortBy = "id"
	}
	order := q.Get("order")
	if order == "" {
		order = "asc"
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	list, err := r.svc.List(filter, sortBy, order, limit, offset)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, list)
}
