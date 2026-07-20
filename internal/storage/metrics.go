package storage

import "fmt"

// metricKey generates a consistent key for device+register
func metricKey(deviceID, register string) string {
	return fmt.Sprintf("%s:%s", deviceID, register)
}