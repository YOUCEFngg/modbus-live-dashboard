package config

import (
	"fmt"
	"os"

	"github.com/YOUCEFngg/modbus-live-dashboard/internal/models"
	"gopkg.in/yaml.v3"
)

// Config holds the entire application configuration
type Config struct {
	Server  ServerConfig   `yaml:"server"`
	Devices []models.Device `yaml:"devices"`
}

// ServerConfig holds HTTP server settings
type ServerConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

// Load reads config from file path
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Set defaults
	if cfg.Server.Host == "" {
		cfg.Server.Host = "0.0.0.0"
	}
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}

	return &cfg, nil
}