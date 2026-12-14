package simulator

import (
	"context"
	"log"
	"math"
	"time"
)

// TODO: Implement pause/resume for simulation.
// Must preserve remaining movement duration and pause temperature progression.
func (s *Simulator) waitForTemperature(
	ctx context.Context,
	nozzle bool,
	target float64,
) error {
	ticker := time.NewTicker(TemperatureUpdateInterval)
	defer ticker.Stop()

	log.Printf("Waiting for temperature: %.1f°C", target)

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		currentNozzle, currentBed, _, _ := s.printer.Temperatures()

		current := currentBed
		if nozzle {
			current = currentNozzle
		}

		if math.Abs(current-target) < 0.01 {
			log.Printf("Temperature reached: %.1f°C", target)
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:
			s.updateTemperatures()
			s.logTemperatures()
		}
	}
}

// TODO: Implement pause/resume for simulation.
// Must preserve remaining movement duration and pause temperature progression.
func (s *Simulator) wait(ctx context.Context, duration time.Duration) error {
	if duration <= 0 {
		return nil
	}

	ticker := time.NewTicker(TemperatureUpdateInterval)
	defer ticker.Stop()

	timer := time.NewTimer(duration)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:
			s.updateTemperatures()
			s.logTemperatures()

		case <-timer.C:
			s.updateTemperatures()
			return nil
		}
	}
}

func (s *Simulator) updateTemperatures() {
	nozzle, bed, targetNozzle, targetBed := s.printer.Temperatures()

	step := TemperatureUpdateInterval.Seconds() * SimulationHeatingSpeedMultiplier

	nozzle = approachTemperature(nozzle, targetNozzle, NozzleHeatingRate*step)
	bed = approachTemperature(bed, targetBed, BedHeatingRate*step)

	s.printer.UpdateTemperatures(nozzle, bed)
}

func approachTemperature(current, target, step float64) float64 {
	if current < target {
		current += step
		if current > target {
			return target
		}
	} else if current > target {
		current -= step
		if current < target {
			return target
		}
	}

	return current
}

func (s *Simulator) logTemperatures() {
	nozzle, bed, targetNozzle, targetBed := s.printer.Temperatures()

	log.Printf(
		"Temperatures | Nozzle: %.1f°C / %.1f°C target | Bed: %.1f°C / %.1f°C target",
		nozzle,
		targetNozzle,
		bed,
		targetBed,
	)
}
