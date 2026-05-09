// Package metrics exposes Prometheus metrics for the notification service.
package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics holds all Prometheus collectors for the service.
type Metrics struct {
	rpcCallsTotal  *prometheus.CounterVec
	rpcErrorsTotal *prometheus.CounterVec
	rpcDuration    *prometheus.HistogramVec
}

// New registers and returns a Metrics instance.
func New() *Metrics {
	return &Metrics{
		rpcCallsTotal: promauto.NewCounterVec(prometheus.CounterOpts{
			Namespace: "notification",
			Name:      "rpc_calls_total",
			Help:      "Total number of gRPC calls received.",
		}, []string{"method"}),

		rpcErrorsTotal: promauto.NewCounterVec(prometheus.CounterOpts{
			Namespace: "notification",
			Name:      "rpc_errors_total",
			Help:      "Total number of gRPC calls that returned an error.",
		}, []string{"method"}),

		rpcDuration: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "notification",
			Name:      "rpc_duration_seconds",
			Help:      "Histogram of gRPC call durations.",
			Buckets:   prometheus.DefBuckets,
		}, []string{"method"}),
	}
}

// IncRPCCall increments the total calls counter for the given method.
func (m *Metrics) IncRPCCall(method string) {
	m.rpcCallsTotal.WithLabelValues(method).Inc()
}

// IncRPCError increments the error counter for the given method.
func (m *Metrics) IncRPCError(method string) {
	m.rpcErrorsTotal.WithLabelValues(method).Inc()
}

// RPCTimer is a helper returned by NewRPCTimer.
type RPCTimer struct {
	start  time.Time
	method string
	hist   *prometheus.HistogramVec
}

// NewRPCTimer starts a timer for the given RPC method.
func (m *Metrics) NewRPCTimer(method string) *RPCTimer {
	return &RPCTimer{start: time.Now(), method: method, hist: m.rpcDuration}
}

// ObserveDuration records elapsed time since the timer was started.
func (t *RPCTimer) ObserveDuration() {
	t.hist.WithLabelValues(t.method).Observe(time.Since(t.start).Seconds())
}

// Handler returns the Prometheus HTTP handler for the /metrics endpoint.
func Handler() http.Handler {
	return promhttp.Handler()
}
