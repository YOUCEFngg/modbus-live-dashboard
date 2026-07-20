package server

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/YOUCEFngg/modbus-live-dashboard/internal/models"
	"github.com/YOUCEFngg/modbus-live-dashboard/internal/storage"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins (dev only)
	},
}

// WebSocketManager handles all WebSocket connections
type WebSocketManager struct {
	storage   storage.Storage
	clients   map[*websocket.Conn]bool
	mu        sync.Mutex
	broadcast chan models.MetricUpdate
}

func NewWebSocketManager(storage storage.Storage, updates chan models.MetricUpdate) *WebSocketManager {
	return &WebSocketManager{
		storage:   storage,
		clients:   make(map[*websocket.Conn]bool),
		broadcast: updates,
	}
}

func (wsm *WebSocketManager) Start() {
	for update := range wsm.broadcast {
		wsm.broadcastToAll(update)
	}
}

// HandleConnection upgrades HTTP to WebSocket
func (wsm *WebSocketManager) HandleConnection(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	// Add client
	wsm.mu.Lock()
	wsm.clients[conn] = true
	wsm.mu.Unlock()

	log.Printf("Client connected. Total: %d", len(wsm.clients))

	// Send current data
	wsm.sendCurrentData(conn)

	// Keep connection alive until client disconnects
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}

	// Remove client
	wsm.mu.Lock()
	delete(wsm.clients, conn)
	wsm.mu.Unlock()
	log.Printf("Client disconnected. Total: %d", len(wsm.clients))
}

func (wsm *WebSocketManager) broadcastToAll(update models.MetricUpdate) {
	msg := models.WSMessage{
		Type:      "metric",
		DeviceID:  update.DeviceID,
		Register:  update.Register,
		Value:     update.Value,
		Unit:      update.Unit,
		Timestamp: update.Timestamp,
	}

	wsm.mu.Lock()
	defer wsm.mu.Unlock()

	for client := range wsm.clients {
		if err := client.WriteJSON(msg); err != nil {
			log.Printf("Failed to send to client: %v", err)
			client.Close()
			delete(wsm.clients, client)
		}
	}
}

func (wsm *WebSocketManager) sendCurrentData(conn *websocket.Conn) {
	// This would send all current metrics - simplified for now
}

