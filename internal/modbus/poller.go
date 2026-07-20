package modbus

import (
	"context"
	"log"
	"time"

	"github.com/YOUCEFngg/modbus-live-dashboard/internal/models"
	"github.com/YOUCEFngg/modbus-live-dashboard/internal/storage"
)

// Poller continuously reads data from a Modbus device
type Poller struct {
	device  models.Device
	client  *Client
	storage storage.Storage
	updates chan<- models.MetricUpdate
}

// NewPoller creates a new poller for a device
func NewPoller(device models.Device, storage storage.Storage, updates chan<- models.MetricUpdate) *Poller {
	return &Poller{
		device:  device,
		storage: storage,
		updates: updates,
	}
}

// Start begins polling the device until context is cancelled
func (p *Poller) Start(ctx context.Context) {
	interval, err := time.ParseDuration(p.device.PollInterval)
	if err != nil || interval <= 0 {
		interval = 5 * time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Initial poll
	p.poll()

	for {
		select {
		case <-ctx.Done():
			log.Printf("Poller stopped for device %s", p.device.ID)
			return
		case <-ticker.C:
			p.poll()
		}
	}
}

func (p *Poller) poll() {
	// Connect if not connected
	if p.client == nil || !p.client.IsConnected() {
		p.client = NewClient(p.device)
		if err := p.client.Connect(); err != nil {
			log.Printf("Failed to connect to %s: %v", p.device.ID, err)
			return
		}
		log.Printf("Connected to device %s", p.device.ID)
	}

	// Read all registers
	for _, reg := range p.device.Registers {
		value, err := p.client.ReadRegister(reg)
		if err != nil {
			log.Printf("Failed to read %s from %s: %v", reg.Description, p.device.ID, err)
			continue
		}

		update := models.MetricUpdate{
			DeviceID:  p.device.ID,
			Register:  reg.Description,
			Value:     value,
			Unit:      reg.Unit,
			Timestamp: time.Now(),
		}

		// Send to storage
		p.storage.Store(update)

		// Send to WebSocket broadcaster
		select {
		case p.updates <- update:
		default:
			log.Printf("Update channel full, dropping metric")
		}
	}
}
