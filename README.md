# Modbus Live Dashboard

A lightweight, single-binary Go application that polls industrial Modbus devices and streams real-time metrics to a web dashboard via WebSockets.

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go&logoColor=white" />
  <img src="https://img.shields.io/badge/Modbus-TCP%2FRTU-blue?style=flat" />
  <img src="https://img.shields.io/badge/Docker-Available-2496ED?style=flat&logo=docker&logoColor=white" />
  <img src="https://img.shields.io/badge/License-MIT-green?style=flat" />
</p>

---

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [System Schema](#system-schema)
- [Project Structure](#project-structure)
- [Data Flow Diagram](#data-flow-diagram)
- [Features](#features)
- [Quick Start](#quick-start)
- [Configuration](#configuration)
- [API Reference](#api-reference)
- [WebSocket Protocol](#websocket-protocol)
- [Deployment](#deployment)
- [Development](#development)
- [Screenshots](#screenshots)
- [Tech Stack](#tech-stack)

---

## Overview

**Modbus Live Dashboard** connects to Modbus TCP/RTU devices, reads holding registers and input registers, converts raw data to meaningful metrics, and displays them on a real-time web dashboard.

### Use Cases
- 🏭 Factory floor monitoring (temperature, pressure, vibration)
- ⚡ Solar inverter data collection
- 🌡️ HVAC system monitoring
- 💧 Water treatment plant sensors
- 🔋 Battery management systems

---

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           MODBUS LIVE DASHBOARD                              │
│                                                                              │
│  ┌──────────────┐     ┌──────────────┐     ┌──────────────┐                │
│  │   Modbus     │     │   Poller     │     │   Storage    │                │
│  │   Client     │────▶│  Service     │────▶│  (Ring       │                │
│  │  (TCP/RTU)   │     │ (Goroutine)  │     │   Buffer)    │                │
│  └──────────────┘     └──────────────┘     └──────┬───────┘                │
│         ▲                                         │                          │
│         │                                         │                          │
│         │    ┌──────────────┐     ┌──────────────┐│                          │
│         └───▶│   Parser     │     │  WebSocket   ││                          │
│              │ (Data Types) │     │   Server     │◀┘                          │
│              └──────────────┘     └──────┬───────┘                           │
│                                          │                                   │
│                                          ▼                                   │
│                              ┌──────────────────────┐                        │
│                              │   Browser Dashboard  │                        │
│                              │   (Chart.js + WS)    │                        │
│                              └──────────────────────┘                        │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Design Principles

| Principle | Implementation |
|-----------|---------------|
| **Concurrency** | Each device runs in its own goroutine with independent polling intervals |
| **Decoupling** | Channels connect poller → storage → WebSocket (no shared state) |
| **Extensibility** | Storage interface allows swapping memory → InfluxDB/Redis |
| **Graceful Shutdown** | `context.Context` propagates cancellation through all goroutines |
| **Zero Dependencies** | Single binary with embedded static files |

---

## System Schema

### Entity Relationship

```
┌─────────────────┐       ┌─────────────────┐       ┌─────────────────┐
│    Device       │       │    Register     │       │    Metric       │
├─────────────────┤       ├─────────────────┤       ├─────────────────┤
│ ID              │       │ Address         │       │ Timestamp       │
│ Name            │       │ Type            │       │ Value           │
│ Protocol        │◄─────│ DeviceID        │◄─────│ RegisterID      │
│ Host            │       │ DataType        │       │ DeviceID        │
│ Port            │       │ Scale           │       └─────────────────┘
│ UnitID          │       │ Offset          │
│ PollInterval    │       │ Description     │
└─────────────────┘       └─────────────────┘
```

### Data Types Supported

| Raw Type | Go Type | Description | Example |
|----------|---------|-------------|---------|
| `uint16` | `uint16` | Single register | Status flags |
| `uint32` | `uint32` | Two registers (big-endian) | Counter values |
| `float32` | `float32` | IEEE 754 (two registers) | Temperature, pressure |
| `int32` | `int32` | Signed 32-bit | Position values |
| `bool` | `bool` | Single bit from coil | Alarm state |

### Configuration Schema (YAML)

```yaml
# config.yaml schema
server:
  host: "0.0.0.0"           # string: HTTP server bind address
  port: 8080                # int: HTTP server port
  ws_path: "/ws"            # string: WebSocket endpoint path

devices:
  - id: "plc-01"            # string: unique device identifier
    name: "Main PLC"        # string: human-readable name
    protocol: "tcp"         # string: "tcp" | "rtu"
    host: "192.168.1.100"   # string: IP address (TCP) or serial port (RTU)
    port: 502               # int: Modbus port (TCP) or baud rate (RTU)
    unit_id: 1              # int: Modbus slave ID
    poll_interval: "5s"     # duration: polling frequency
    timeout: "3s"           # duration: connection timeout
    registers:
      - address: 100        # int: Modbus register address
        type: "holding"     # string: "holding" | "input" | "coil" | "discrete"
        data_type: "float32" # string: "uint16" | "uint32" | "float32" | "int32" | "bool"
        scale: 1.0          # float: multiplier for raw value
        offset: 0.0         # float: additive offset
        description: "Temperature" # string: metric label
        unit: "°C"          # string: unit symbol
```

---

## Project Structure

```
modbus-live-dashboard/
│
├── cmd/
│   └── dashboard/
│       └── main.go                    # Application entry point
│
├── internal/
│   ├── modbus/
│   │   ├── client.go                  # Modbus connection wrapper
│   │   ├── poller.go                  # Background polling service
│   │   └── parser.go                  # Raw data → typed values
│   │
│   ├── server/
│   │   ├── http.go                    # HTTP server setup
│   │   ├── handlers.go                # REST API handlers
│   │   └── websocket.go               # WebSocket connection manager
│   │
│   ├── storage/
│   │   ├── interface.go               # Storage interface definition
│   │   ├── memory.go                  # In-memory ring buffer implementation
│   │   └── metrics.go                 # Metric model definitions
│   │
│   ├── config/
│   │   └── config.go                  # YAML configuration loader
│   │
│   └── models/
│       └── models.go                  # Core data structures
│
├── web/
│   ├── index.html                     # Single-page dashboard
│   ├── app.js                         # Chart.js + WebSocket client
│   └── style.css                      # Dashboard styling
│
├── config.yaml                        # Device configuration
├── go.mod                             # Go module definition
├── go.sum                             # Dependency checksums
├── Dockerfile                         # Multi-stage build
├── docker-compose.yml                 # Full stack deployment
├── Makefile                           # Build automation
└── README.md                          # This file
```

---

## Data Flow Diagram

### Polling Flow

```
┌─────────┐    ┌─────────────┐    ┌─────────────┐    ┌─────────────┐    ┌─────────┐
│  Timer  │───▶│ Read Holding │───▶│  Parse Raw  │───▶│   Apply     │───▶│  Store  │
│ Trigger │    │ Registers FC3│    │  Data Type  │    │ Scale+Offset│    │ in Ring │
│ (ticker)│    │ (simonvetter)│    │ (big-endian)│    │ (config)    │    │ Buffer  │
└─────────┘    └─────────────┘    └─────────────┘    └─────────────┘    └────┬────┘
                                                                              │
                                                                              ▼
┌─────────┐    ┌─────────────┐    ┌─────────────┐    ┌─────────────┐    ┌─────────┐
│  Client │◄───│  WebSocket  │◄───│  JSON       │◄───│  Read Last  │◄───│  Ring   │
│ Browser │    │  Broadcast  │    │  Marshal    │    │  N Points   │    │ Buffer  │
└─────────┘    └─────────────┘    └─────────────┘    └─────────────┘    └─────────┘
```

### WebSocket Message Flow

```
┌─────────────────┐
│  Client Connect │
│   to /ws        │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Subscribe to   │
│  Metric Channel │
└────────┬────────┘
         │
         ▼
┌─────────────────┐     ┌─────────────────┐
│  Poll for New   │◄────│  New Metric     │
│  Messages       │     │  Published      │
└────────┬────────┘     └─────────────────┘
         │
         ▼
┌─────────────────┐
│  Write JSON to  │
│  WebSocket      │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Client Receive │
│  & Update Chart │
└─────────────────┘
```

---

## Features

### Core
- ✅ **Modbus TCP & RTU** support via `simonvetter/modbus`
- ✅ **Multiple devices** polled concurrently with goroutines
- ✅ **Real-time dashboard** with Chart.js and WebSockets
- ✅ **Zero external runtime dependencies** — single static binary
- ✅ **Embedded web assets** using Go 1.16+ `embed` package
- ✅ **Graceful shutdown** with context cancellation
- ✅ **Auto-reconnect** with exponential backoff
- ✅ **Configurable data types** (uint16, uint32, float32, int32, bool)

### Dashboard
- 📊 Live line charts updating every poll cycle
- 📈 Historical view (last 100 points per metric)
- 🎨 Color-coded metrics by device
- 📱 Responsive design (mobile-friendly)
- 🔌 Connection status indicator
- ⏱️ Timestamp display

### API
- 🔌 `GET /ws` — WebSocket stream (real-time updates)
- 📊 `GET /api/metrics` — Latest values for all metrics
- 📜 `GET /api/metrics/{device}/{register}/history` — Historical data points
- 📋 `GET /api/devices` — List configured devices
- ❤️ `GET /health` — Health check endpoint

---

## Quick Start

### Prerequisites
- Go 1.22+
- A Modbus device (or use the [Modbus simulator](#modbus-simulator) below)

### 1. Clone & Build

```bash
git clone https://github.com/yourusername/modbus-live-dashboard.git
cd modbus-live-dashboard
go build -o dashboard cmd/dashboard/main.go
```

### 2. Configure

Edit `config.yaml`:

```yaml
server:
  host: "0.0.0.0"
  port: 8080

devices:
  - id: "plc-01"
    name: "Temperature Sensor"
    protocol: "tcp"
    host: "192.168.1.100"
    port: 502
    unit_id: 1
    poll_interval: "2s"
    registers:
      - address: 0
        type: "holding"
        data_type: "float32"
        description: "Temperature"
        unit: "°C"
```

### 3. Run

```bash
./dashboard -config config.yaml
```

### 4. Open Dashboard

Navigate to `http://localhost:8080`

---

## Configuration

### Full Configuration Example

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  ws_path: "/ws"
  read_timeout: "10s"
  write_timeout: "10s"

storage:
  type: "memory"           # "memory" | "influxdb" (future)
  max_points: 1000         # per metric

devices:
  - id: "factory-plc"
    name: "Factory Floor PLC"
    protocol: "tcp"
    host: "192.168.1.50"
    port: 502
    unit_id: 1
    poll_interval: "5s"
    timeout: "3s"
    retry:
      max_attempts: 5
      backoff: "2s"
    registers:
      - address: 100
        type: "holding"
        data_type: "float32"
        scale: 0.1
        offset: -40.0
        description: "Ambient Temperature"
        unit: "°C"

      - address: 102
        type: "holding"
        data_type: "uint32"
        scale: 1.0
        description: "Total Production Count"
        unit: "units"

      - address: 200
        type: "coil"
        data_type: "bool"
        description: "Emergency Stop"
        unit: ""

  - id: "solar-inverter"
    name: "Solar Inverter"
    protocol: "tcp"
    host: "192.168.1.60"
    port: 502
    unit_id: 2
    poll_interval: "10s"
    registers:
      - address: 300
        type: "input"
        data_type: "float32"
        scale: 0.01
        description: "DC Voltage"
        unit: "V"

      - address: 302
        type: "input"
        data_type: "float32"
        scale: 0.01
        description: "AC Power Output"
        unit: "W"
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DASHBOARD_CONFIG` | Path to config file | `./config.yaml` |
| `DASHBOARD_LOG_LEVEL` | Logging level | `info` |
| `DASHBOARD_STORAGE_TYPE` | Storage backend | `memory` |

---

## API Reference

### REST Endpoints

#### `GET /health`
Health check.

```json
{
  "status": "healthy",
  "uptime": "2h15m30s",
  "devices_connected": 2,
  "metrics_tracked": 5
}
```

#### `GET /api/devices`
List all configured devices.

```json
[
  {
    "id": "factory-plc",
    "name": "Factory Floor PLC",
    "protocol": "tcp",
    "host": "192.168.1.50",
    "port": 502,
    "unit_id": 1,
    "status": "connected",
    "last_poll": "2026-07-20T13:05:00Z"
  }
]
```

#### `GET /api/metrics`
Latest values for all metrics.

```json
[
  {
    "device_id": "factory-plc",
    "register": "Ambient Temperature",
    "value": 23.5,
    "unit": "°C",
    "timestamp": "2026-07-20T13:05:00Z"
  }
]
```

#### `GET /api/metrics/{device}/{register}/history?limit=100`
Historical data points.

```json
[
  {
    "value": 23.5,
    "timestamp": "2026-07-20T13:05:00Z"
  },
  {
    "value": 23.6,
    "timestamp": "2026-07-20T13:04:55Z"
  }
]
```

### WebSocket Protocol

#### Connection
```
ws://localhost:8080/ws
```

#### Client → Server
No messages required (server pushes updates).

#### Server → Client (Metric Update)
```json
{
  "type": "metric",
  "device_id": "factory-plc",
  "register": "Ambient Temperature",
  "value": 23.5,
  "unit": "°C",
  "timestamp": "2026-07-20T13:05:00Z"
}
```

#### Server → Client (Device Status)
```json
{
  "type": "status",
  "device_id": "factory-plc",
  "status": "connected",
  "last_poll": "2026-07-20T13:05:00Z"
}
```

---

## Deployment

### Docker

```bash
docker build -t modbus-dashboard .
docker run -p 8080:8080 -v $(pwd)/config.yaml:/app/config.yaml modbus-dashboard
```

### Docker Compose

```yaml
version: '3.8'
services:
  dashboard:
    build: .
    ports:
      - "8080:8080"
    volumes:
      - ./config.yaml:/app/config.yaml
    restart: unless-stopped
```

### Binary (Production)

```bash
CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o dashboard cmd/dashboard/main.go
```

---

## Development

### Modbus Simulator

For testing without hardware, use [modbus-tk](https://github.com/ljean/modbus-tk) or [diagslave](https://www.modbusdriver.com/diagslave.html):

```bash
# Using diagslave (Modbus TCP simulator)
diagslave -m tcp -p 502

# Using Python modbus-tk
pip install modbus-tk
python -m modbus_tk.simulator --modbus-server=tcp
```

### Running Tests

```bash
go test ./...
```

### Adding a New Data Type

1. Add to `internal/modbus/parser.go`:
```go
func parseInt32(raw []byte) (float64, error) {
    if len(raw) != 4 {
        return 0, fmt.Errorf("int32 requires 4 bytes, got %d", len(raw))
    }
    val := int32(binary.BigEndian.Uint32(raw))
    return float64(val), nil
}
```

2. Register in the parser switch statement.

3. Update `config.yaml` schema documentation.

---

## Screenshots

### Dashboard View
```
┌─────────────────────────────────────────────────────────────┐
│  🔌 Connected  |  2 Devices  |  5 Metrics  |  ⏱️ Live      │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│   Temperature (°C)                                          │
│   ┌─────────────────────────────────────────────────────┐   │
│   │    ╱╲                                               │   │
│   │   ╱  ╲    ╱╲                                        │   │
│   │  ╱    ╲  ╱  ╲    ╱╲                                 │   │
│   │ ╱      ╲╱    ╲  ╱  ╲                                │   │
│   │╱              ╲╱    ╲                               │   │
│   └─────────────────────────────────────────────────────┘   │
│   13:00  13:01  13:02  13:03  13:04  13:05               │
│                                                             │
│   ┌─────────────┐  ┌─────────────┐  ┌─────────────┐       │
│   │ 23.5 °C     │  │ 1,234 units │  │ ⚠️ STOP     │       │
│   │ Temperature │  │ Production  │  │ Emergency   │       │
│   └─────────────┘  └─────────────┘  └─────────────┘       │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

---

## Tech Stack

| Layer | Technology | Purpose |
|-------|-----------|---------|
| **Language** | Go 1.22+ | Backend application |
| **Modbus** | `simonvetter/modbus` | Protocol communication |
| **WebSocket** | `gorilla/websocket` | Real-time browser communication |
| **Frontend** | Chart.js | Data visualization |
| **Styling** | Vanilla CSS | Dashboard UI |
| **Config** | YAML | Human-readable device setup |
| **Build** | Make + Docker | Automation & deployment |

---

## Go Skills Demonstrated

| Concept | File | Description |
|---------|------|-------------|
| **Goroutines** | `internal/modbus/poller.go` | Concurrent device polling |
| **Channels** | `internal/storage/memory.go` | Safe metric broadcasting |
| **Interfaces** | `internal/storage/interface.go` | Swappable storage backends |
| **Context** | `cmd/dashboard/main.go` | Graceful shutdown propagation |
| **Embed** | `internal/server/http.go` | Static file embedding |
| **Error Wrapping** | `internal/modbus/client.go` | `fmt.Errorf("%w", err)` |
| **Struct Tags** | `internal/config/config.go` | YAML unmarshaling |
| **HTTP Server** | `internal/server/http.go` | Custom server with timeouts |
| **JSON Encoding** | `internal/server/websocket.go` | Efficient streaming |

---

## License

MIT License — see [LICENSE](LICENSE) for details.

---

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

---

## Acknowledgments

- [simonvetter/modbus](https://github.com/simonvetter/modbus) — Excellent native Go Modbus library
- [Gorilla WebSocket](https://github.com/gorilla/websocket) — Robust WebSocket implementation
- [Chart.js](https://www.chartjs.org/) — Beautiful, simple charts

---

<p align="center">
  Built with ❤️ and Go
</p>