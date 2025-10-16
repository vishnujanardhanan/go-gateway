package handlers

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"
)

type HealthStatus struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Service   string    `json:"service"`
	Version   string    `json:"version"`
}

type HealthChecker struct {
	isReady   *atomic.Value
	startTime time.Time
}

func NewHealthChecker() *HealthChecker {
	ready := &atomic.Value{}
	ready.Store(true)
	return &HealthChecker{
		isReady:   ready,
		startTime: time.Now(),
	}
}

func (h *HealthChecker) HealthHandler(w http.ResponseWriter, r *http.Request) {
	status := HealthStatus{
		Status:    "healthy",
		Timestamp: time.Now(),
		Service:   "api-gateway",
		Version:   "1.0.0",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(status)
}

func (h *HealthChecker) ReadyHandler(w http.ResponseWriter, r *http.Request) {
	if h.isReady.Load().(bool) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ready"))
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte("not ready"))
	}
}
