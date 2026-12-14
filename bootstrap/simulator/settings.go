package simulator

import "time"

const (
	SimulationPrintSpeedMultiplier   = 500.0
	SimulationHeatingSpeedMultiplier = 10.0

	TemperatureUpdateInterval = 250 * time.Millisecond

	ProgressLogInterval = 2 * time.Second

	NozzleHeatingRate = 5.0 // °C per simulated second
	BedHeatingRate    = 2.0 // °C per simulated second

	DefaultFeedRate = 3000.0 // mm/min
)
