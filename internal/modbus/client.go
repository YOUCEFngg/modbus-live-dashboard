package modbus

import (
	"fmt"
	"time"

	"github.com/simonvetter/modbus"
	"github.com/YOUCEFngg/modbus-live-dashboard/internal/models"
)

// Client wraps the modbus library with reconnection logic
type Client struct {
	device   models.Device
	client   *modbus.ModbusClient
	connected bool
}

// NewClient creates a new Modbus client for a device
func NewClient(device models.Device) *Client {
	return &Client{
		device: device,
	}
}

// Connect establishes connection to the Modbus device
func (c *Client) Connect() error {
	var client *modbus.ModbusClient
	var err error

	if c.device.Protocol == "tcp" {
		client, err = modbus.NewClient(&modbus.ClientConfiguration{
			URL:     fmt.Sprintf("tcp://%s:%d", c.device.Host, c.device.Port),
			Timeout: c.getTimeout(),
		})
	} else {
		return fmt.Errorf("unsupported protocol: %s", c.device.Protocol)
	}

	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}

	client.SetUnitId(c.device.UnitID)

	if err := client.Open(); err != nil {
		return fmt.Errorf("failed to open connection: %w", err)
	}

	c.client = client
	c.connected = true
	return nil
}

// ReadRegister reads a single register and returns the float64 value
func (c *Client) ReadRegister(reg models.Register) (float64, error) {
	if !c.connected {
		return 0, fmt.Errorf("client not connected")
	}

	switch reg.Type {
	case "holding":
		return c.readHoldingRegister(reg)
	case "input":
		return c.readInputRegister(reg)
	default:
		return 0, fmt.Errorf("unsupported register type: %s", reg.Type)
	}
}

func (c *Client) readHoldingRegister(reg models.Register) (float64, error) {
	switch reg.DataType {
	case "float32":
		val, err := c.client.ReadFloat32(reg.Address, modbus.HOLDING_REGISTER)
		if err != nil {
			return 0, err
		}
		return float64(val)*reg.Scale + reg.Offset, nil
	case "uint16":
		val, err := c.client.ReadRegister(reg.Address, modbus.HOLDING_REGISTER)
		if err != nil {
			return 0, err
		}
		return float64(val)*reg.Scale + reg.Offset, nil
	default:
		return 0, fmt.Errorf("unsupported data type: %s", reg.DataType)
	}
}

func (c *Client) readInputRegister(reg models.Register) (float64, error) {
	switch reg.DataType {
	case "float32":
		val, err := c.client.ReadFloat32(reg.Address, modbus.INPUT_REGISTER)
		if err != nil {
			return 0, err
		}
		return float64(val)*reg.Scale + reg.Offset, nil
	default:
		return 0, fmt.Errorf("unsupported data type: %s", reg.DataType)
	}
}

// Close disconnects from the device
func (c *Client) Close() error {
	if c.client != nil {
		c.connected = false
		return c.client.Close()
	}
	return nil
}

// IsConnected returns connection status
func (c *Client) IsConnected() bool {
	return c.connected
}

func (c *Client) getTimeout() time.Duration {
	d, err := time.ParseDuration(c.device.Timeout)
	if err != nil || d == 0 {
		return 5 * time.Second
	}
	return d
}

// Reconnect closes old connection and creates new one
func (c *Client) Reconnect() error {
	c.Close()
	return c.Connect()
}