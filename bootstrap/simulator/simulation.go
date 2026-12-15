package simulator

import (
	"context"
	"fmt"
	"go3d/bootstrap/simulator/gcode"
	"log"
	"math"
	"strconv"
	"strings"
	"time"
)

type position struct {
	x, y, z float64
}

type simulationState struct {
	position        position
	absolute        bool
	feedRate        float64
	pendingDuration time.Duration
}

func (s *Simulator) runSimulation(ctx context.Context, filepath string) error {
	parsed, err := gcode.ParseFile(filepath)
	if err != nil {
		return err
	}

	log.Printf("Starting simulation: %s", filepath)
	logMetadata(parsed.Metadata)

	state := simulationState{
		absolute: true,
		feedRate: DefaultFeedRate,
	}

	log.Printf("Found %d layers", len(parsed.Layers))

	started := time.Now()
	lastProgressLog := started

	for lineNumber, line := range parsed.Lines {
		if err := s.waitIfPaused(ctx); err != nil {
			return err
		}

		if err := ctx.Err(); err != nil {
			return err
		}

		if err := s.processLine(ctx, line, &state); err != nil {
			return fmt.Errorf("G-code line %d: %w", lineNumber+1, err)
		}

		progress := float64(lineNumber+1) / float64(len(parsed.Lines)) * 100
		s.printer.UpdateProgress(progress)

		if time.Since(lastProgressLog) >= ProgressLogInterval {
			logProgress(started, lineNumber+1, len(parsed.Lines))
			lastProgressLog = time.Now()
		}
	}

	// TODO normally these go in parallel
	s.waitForTemperature(ctx, true, 0)
	s.waitForTemperature(ctx, false, 0)

	if state.pendingDuration > 0 {
		if err := s.wait(ctx, state.pendingDuration); err != nil {
			return err
		}
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	return nil
}

func logMetadata(metadata gcode.Metadata) {
	for _, key := range []string{
		"estimated_print_time",
		"estimated_printing_time",
		"print_time",
		"total_print_time",
	} {
		if value, ok := metadata.Values[key]; ok {
			log.Printf("Estimated print duration: %s", value)
			break
		}
	}

	for _, key := range []string{
		"filament_type",
		"material_type",
		"filament_material",
	} {
		if value, ok := metadata.Values[key]; ok {
			log.Printf("Material type: %s", value)
			break
		}
	}
}

func (s *Simulator) processLine(
	ctx context.Context,
	line string,
	state *simulationState,
) error {
	// Strip semicolon comments.
	if i := strings.Index(line, ";"); i >= 0 {
		line = line[:i]
	}

	fields := strings.Fields(strings.ToUpper(strings.TrimSpace(line)))
	if len(fields) == 0 {
		return nil
	}

	command := fields[0]
	values := parseParameters(fields[1:])

	switch command {
	case "G90":
		state.absolute = true

	case "G91":
		state.absolute = false

	case "G92":
		if v, ok := values["X"]; ok {
			state.position.x = v
		}
		if v, ok := values["Y"]; ok {
			state.position.y = v
		}
		if v, ok := values["Z"]; ok {
			state.position.z = v
		}

	case "G0", "G1":
		return s.simulateMovement(ctx, values, state)

	case "M104":
		if v, ok := values["S"]; ok {
			s.printer.SetTargetNozzleTemperature(v)
		}

	case "M109":
		if v, ok := values["S"]; ok {
			s.printer.SetTargetNozzleTemperature(v)
			return s.waitForTemperature(ctx, true, v)
		}

	case "M140":
		if v, ok := values["S"]; ok {
			s.printer.SetTargetBedTemperature(v)
		}

	case "M190":
		if v, ok := values["S"]; ok {
			s.printer.SetTargetBedTemperature(v)
			return s.waitForTemperature(ctx, false, v)
		}
	}

	return nil
}

func parseParameters(fields []string) map[string]float64 {
	values := make(map[string]float64)

	for _, field := range fields {
		if len(field) < 2 {
			continue
		}

		key := field[:1]

		value, err := strconv.ParseFloat(field[1:], 64)
		if err != nil {
			continue
		}

		values[key] = value
	}

	return values
}

func (s *Simulator) simulateMovement(
	ctx context.Context,
	values map[string]float64,
	state *simulationState,
) error {
	if feed, ok := values["F"]; ok && feed > 0 {
		state.feedRate = feed
	}

	if state.feedRate <= 0 {
		return fmt.Errorf("invalid feed rate")
	}

	old := state.position
	next := old

	update := func(current *float64, key string) {
		if value, ok := values[key]; ok {
			if state.absolute {
				*current = value
			} else {
				*current += value
			}
		}
	}

	update(&next.x, "X")
	update(&next.y, "Y")
	update(&next.z, "Z")

	dx := next.x - old.x
	dy := next.y - old.y
	dz := next.z - old.z

	distance := math.Sqrt(dx*dx + dy*dy + dz*dz)

	state.position = next

	if distance == 0 {
		return nil
	}

	// Feed rate is mm/min. Convert movement duration to seconds.
	durationSeconds := (distance / state.feedRate) * 60

	duration := time.Duration(
		durationSeconds / SimulationPrintSpeedMultiplier * float64(time.Second),
	)

	state.pendingDuration += duration

	// Accumulate time, only yield periodically to not starve our routine
	if state.pendingDuration < 50*time.Millisecond {
		return nil
	}

	pending := state.pendingDuration
	state.pendingDuration = 0

	return s.wait(ctx, pending)
}

func logProgress(
	started time.Time,
	lineNumber int,
	totalLines int,
) {
	percentage := float64(lineNumber) / float64(totalLines) * 100

	elapsed := time.Since(started)

	log.Printf(
		"Print progress: %.1f%% | G-code line %d/%d | Elapsed: %s",
		percentage,
		lineNumber,
		totalLines,
		elapsed.Round(time.Second),
	)
}

func (s *Simulator) waitIfPaused(ctx context.Context) error {
	for {
		s.mu.Lock()
		paused := s.paused
		signal := s.pauseSignal
		s.mu.Unlock()

		if !paused {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-signal:
		}
	}
}
