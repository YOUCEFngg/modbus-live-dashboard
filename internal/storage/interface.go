package storage

import "github.com/YOUCEFngg/modbus-live-dashboard/internal/models"

// Storage defines the contract for all storage backends
type Storage interface {
	// Store saves a new metric update
	Store(update models.MetricUpdate)

	// GetLatest returns the most recent metric for a device/register
	GetLatest(deviceID, register string) (models.Metric, bool)

	// GetHistory returns the last N data points for a device/register
	GetHistory(deviceID, register string, limit int) []models.Metric

	// Subscribe returns a channel that receives all new updates
	Subscribe() chan models.MetricUpdate

	// Unsubscribe removes a subscriber channel
	Unsubscribe(ch chan models.MetricUpdate)
}