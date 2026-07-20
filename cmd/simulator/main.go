package main

import (
	"fmt"
	"log"
	"math"
	"time"

	"github.com/simonvetter/modbus"
)

// SimulatorHandler implements modbus.RequestHandler interface
type SimulatorHandler struct{}

// HandleCoils - FC 01 (not implemented)
func (h *SimulatorHandler) HandleCoils(req *modbus.CoilsRequest) (res []bool, err error) {
	return nil, modbus.ErrIllegalFunction
}

// HandleDiscreteInputs - FC 02 (not implemented)
func (h *SimulatorHandler) HandleDiscreteInputs(req *modbus.DiscreteInputsRequest) (res []bool, err error) {
	return nil, modbus.ErrIllegalFunction
}

// HandleHoldingRegisters - FC 03 (OUR FAKE DATA!)
func (h *SimulatorHandler) HandleHoldingRegisters(req *modbus.HoldingRegistersRequest) (res []uint16, err error) {
	// Generate fake temperature: sine wave 20-30°C
	temp := 25.0 + 5.0*math.Sin(float64(time.Now().Unix())/10.0)
	
	// Convert float32 → IEEE 754 → two uint16 registers
	bits := math.Float32bits(float32(temp))
	reg1 := uint16(bits >> 16)     // High word
	reg2 := uint16(bits & 0xFFFF)  // Low word
	
	return []uint16{reg1, reg2}, nil
}

// HandleInputRegisters - FC 04 (not implemented)
func (h *SimulatorHandler) HandleInputRegisters(req *modbus.InputRegistersRequest) (res []uint16, err error) {
	return nil, modbus.ErrIllegalFunction
}

func main() {
	handler := &SimulatorHandler{}
	
	server, err := modbus.NewServer(&modbus.ServerConfiguration{
		URL:        "tcp://0.0.0.0:1502",
		Timeout:    5 * time.Second,
		MaxClients: 5,
	}, handler)
	
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("🚀 Modbus Simulator running on port 1502")
	fmt.Println("📊 Fake temperature: 20-30°C sine wave")
	fmt.Println("Press Ctrl+C to stop")

	if err := server.Start(); err != nil {
		log.Fatal(err)
	}

	select {} // Keep running forever
}