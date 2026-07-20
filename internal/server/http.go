package server

import (
	"fmt"
	"log"
	"net/http"

	"github.com/YOUCEFngg/modbus-live-dashboard/internal/models"
	"github.com/YOUCEFngg/modbus-live-dashboard/internal/storage"
)

type Server struct {
	storage   storage.Storage
	wsManager *WebSocketManager
}

func NewServer(storage storage.Storage, updates chan models.MetricUpdate) *Server {
	wsManager := NewWebSocketManager(storage, updates)
	go wsManager.Start()
	
	return &Server{
		storage:   storage,
		wsManager: wsManager,
	}
}

func (s *Server) Start(addr string) error {
	http.HandleFunc("/health", s.handleHealth)
	http.HandleFunc("/api/devices", s.handleDevices)
	http.HandleFunc("/api/metrics", s.handleMetrics)
	http.HandleFunc("/api/metrics/", s.handleMetricHistory)
	http.HandleFunc("/ws", s.wsManager.HandleConnection)
	
	log.Printf("HTTP server starting on %s", addr)
	return http.ListenAndServe(addr, nil)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w, `{"status":"healthy"}`)
}