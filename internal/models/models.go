package models

import "time"

// Device represents a Modbus device configuration and runtime state
type Device struct {
	ID           string      `yaml:"id"`
	Name         string      `yaml:"name"`
	Protocol     string      `yaml:"protocol"` // "tcp" or "rtu"
	Host         string      `yaml:"host"`
	Port         int         `yaml:"port"`
	UnitID       uint8       `yaml:"unit_id"`
	PollInterval string      `yaml:"poll_interval"`
	Timeout      string      `yaml:"timeout"`
	Registers    []Register  `yaml:"registers"`
	Status       DeviceStatus `yaml:"-"` // runtime field, not from config
	LastPoll     time.Time    `yaml:"-"` // runtime field
}

// Register defines a single Modbus register to read
type Register struct {
	Address     uint16  `yaml:"address"`
	Type        string  `yaml:"type"`        // "holding", "input", "coil", "discrete"
	DataType    string  `yaml:"data_type"`   // "uint16", "uint32", "float32", "int32", "bool"
	Scale       float64 `yaml:"scale"`
	Offset      float64 `yaml:"offset"`
	Description string  `yaml:"description"`
	Unit        string  `yaml:"unit"`
}

// Metric is a single data point read from a device
type Metric struct {
	DeviceID   string    `json:"device_id"`
	Register   string    `json:"register"`    // Description field
	Value      float64   `json:"value"`
	Unit       string    `json:"unit"`
	Timestamp  time.Time `json:"timestamp"`
}

// DeviceStatus represents connection state
type DeviceStatus string

const (
	StatusConnected    DeviceStatus = "connected"
	StatusDisconnected DeviceStatus = "disconnected"
	StatusError        DeviceStatus = "error"
)

// MetricUpdate is sent through channels from poller to storage
type MetricUpdate struct {
	DeviceID  string
	Register  string
	Value     float64
	Unit      string
	Timestamp time.Time
}

// WSMessage is sent to WebSocket clients
type WSMessage struct {
	Type      string    `json:"type"` // "metric" or "status"
	DeviceID  string    `json:"device_id,omitempty"`
	Register  string    `json:"register,omitempty"`
	Value     float64   `json:"value,omitempty"`
	Unit      string    `json:"unit,omitempty"`
	Status    string    `json:"status,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}