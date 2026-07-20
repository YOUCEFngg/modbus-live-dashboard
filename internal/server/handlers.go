package server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/YOUCEFngg/modbus-live-dashboard/internal/models"
)

func (s *Server) handleDevices(w http.ResponseWriter, r *http.Request) {
	// For now, return empty list - we'll add device tracking later
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode([]models.Device{})
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	// Return latest metrics for all devices
	// This is a simplified version
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode([]models.Metric{})
}

func (s *Server) handleMetricHistory(w http.ResponseWriter, r *http.Request) {
	// URL: /api/metrics/{device}/{register}/history?limit=100
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 6 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	
	deviceID := parts[3]
	register := parts[4]
	
	limit := 100
	if l := r.URL.Query().Get("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			limit = n
		}
	}
	
	history := s.storage.GetHistory(deviceID, register, limit)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}