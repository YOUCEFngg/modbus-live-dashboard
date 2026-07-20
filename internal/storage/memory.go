package storage

import (
	"sync"

	"github.com/YOUCEFngg/modbus-live-dashboard/internal/models"
)

// MemoryStorage implements Storage interface with in-memory ring buffer
type MemoryStorage struct {
	mu          sync.RWMutex
	data        map[string][]models.Metric
	subscribers map[chan models.MetricUpdate]bool
	maxPoints   int
}

// NewMemoryStorage creates a new memory storage with ring buffer
func NewMemoryStorage(maxPoints int) *MemoryStorage {
	if maxPoints <= 0 {
		maxPoints = 1000
	}
	return &MemoryStorage{
		data:        make(map[string][]models.Metric),
		subscribers: make(map[chan models.MetricUpdate]bool),
		maxPoints:   maxPoints,
	}
}

// Store saves a metric and broadcasts to subscribers
func (s *MemoryStorage) Store(update models.MetricUpdate) {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := update.DeviceID + ":" + update.Register
	metric := models.Metric{
		DeviceID:  update.DeviceID,
		Register:  update.Register,
		Value:     update.Value,
		Unit:      update.Unit,
		Timestamp: update.Timestamp,
	}

	s.data[key] = append(s.data[key], metric)
	if len(s.data[key]) > s.maxPoints {
		s.data[key] = s.data[key][1:]
	}

	for ch := range s.subscribers {
		select {
		case ch <- update:
		default:
		}
	}
}

// GetLatest returns the most recent metric
func (s *MemoryStorage) GetLatest(deviceID, register string) (models.Metric, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := deviceID + ":" + register
	points, exists := s.data[key]
	if !exists || len(points) == 0 {
		return models.Metric{}, false
	}
	return points[len(points)-1], true
}

// GetHistory returns last N data points
func (s *MemoryStorage) GetHistory(deviceID, register string, limit int) []models.Metric {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := deviceID + ":" + register
	points, exists := s.data[key]
	if !exists {
		return nil
	}

	if limit >= len(points) {
		result := make([]models.Metric, len(points))
		copy(result, points)
		return result
	}

	result := make([]models.Metric, limit)
	copy(result, points[len(points)-limit:])
	return result
}

// Subscribe creates a new subscriber channel
func (s *MemoryStorage) Subscribe() chan models.MetricUpdate {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch := make(chan models.MetricUpdate, 100)
	s.subscribers[ch] = true
	return ch
}

// Unsubscribe removes a subscriber channel
func (s *MemoryStorage) Unsubscribe(ch chan models.MetricUpdate) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.subscribers, ch)
	close(ch)
}
