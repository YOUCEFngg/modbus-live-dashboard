package modbus

import (
	"encoding/binary"
	"fmt"
	"math"
)

func ParseFloat32(raw []byte) (float64, error) {
	if len(raw) != 4 {
		return 0, fmt.Errorf("float32 requires 4 bytes, got %d", len(raw))
	}
	bits := binary.BigEndian.Uint32(raw)
	val := math.Float32frombits(bits)
	return float64(val), nil
}

func ParseUint32(raw []byte) (float64, error) {
	if len(raw) != 4 {
		return 0, fmt.Errorf("uint32 requires 4 bytes, got %d", len(raw))
	}
	return float64(binary.BigEndian.Uint32(raw)), nil
}

func ParseUint16(raw []byte) (float64, error) {
	if len(raw) != 2 {
		return 0, fmt.Errorf("uint16 requires 2 bytes, got %d", len(raw))
	}
	return float64(binary.BigEndian.Uint16(raw)), nil
}

func ParseInt32(raw []byte) (float64, error) {
	if len(raw) != 4 {
		return 0, fmt.Errorf("int32 requires 4 bytes, got %d", len(raw))
	}
	val := int32(binary.BigEndian.Uint32(raw))
	return float64(val), nil
}
