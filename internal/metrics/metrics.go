package metrics

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

type Counters struct {
	RequestsTotal     atomic.Uint64
	RequestsInFlight  atomic.Uint64
	ResponsesTotal200 atomic.Uint64
	ResponsesTotal4xx atomic.Uint64
	ResponsesTotal5xx atomic.Uint64
	TasksCreated      atomic.Uint64
}

type Metrics struct {
	start time.Time
	c     *Counters
}

func New() *Metrics { return &Metrics{start: time.Now(), c: &Counters{}} }

func (m *Metrics) IncInFlight()    { m.c.RequestsInFlight.Add(1) }
func (m *Metrics) DecInFlight()    { m.c.RequestsInFlight.Add(^uint64(0)) }
func (m *Metrics) IncRequests()    { m.c.RequestsTotal.Add(1) }
func (m *Metrics) Inc200()         { m.c.ResponsesTotal200.Add(1) }
func (m *Metrics) Inc4xx()         { m.c.ResponsesTotal4xx.Add(1) }
func (m *Metrics) Inc5xx()         { m.c.ResponsesTotal5xx.Add(1) }
func (m *Metrics) IncTasksCreate() { m.c.TasksCreated.Add(1) }

// /metrics — отдаёт примитивный формат, совместимый с Prometheus exposition (text)
func (m *Metrics) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintf(w, "# HELP app_uptime_seconds Uptime in seconds\n")
		fmt.Fprintf(w, "# TYPE app_uptime_seconds counter\n")
		fmt.Fprintf(w, "app_uptime_seconds %d\n", int(time.Since(m.start).Seconds()))

		fmt.Fprintf(w, "# HELP http_requests_total Total HTTP requests\n# TYPE http_requests_total counter\n")
		fmt.Fprintf(w, "http_requests_total %d\n", m.c.RequestsTotal.Load())

		fmt.Fprintf(w, "# HELP http_requests_in_flight In-flight HTTP requests\n# TYPE http_requests_in_flight gauge\n")
		fmt.Fprintf(w, "http_requests_in_flight %d\n", m.c.RequestsInFlight.Load())

		fmt.Fprintf(w, "# HELP http_responses_total_by_class Total HTTP responses by class\n# TYPE http_responses_total_by_class counter\n")
		fmt.Fprintf(w, "http_responses_total_by_class{class=\"2xx\"} %d\n", m.c.ResponsesTotal200.Load())
		fmt.Fprintf(w, "http_responses_total_by_class{class=\"4xx\"} %d\n", m.c.ResponsesTotal4xx.Load())
		fmt.Fprintf(w, "http_responses_total_by_class{class=\"5xx\"} %d\n", m.c.ResponsesTotal5xx.Load())

		fmt.Fprintf(w, "# HELP tasks_created_total Total created tasks\n# TYPE tasks_created_total counter\n")
		fmt.Fprintf(w, "tasks_created_total %d\n", m.c.TasksCreated.Load())
	})
}
