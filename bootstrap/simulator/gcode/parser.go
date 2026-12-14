package gcode

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ParseFile(path string) (*File, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open gcode file: %w", err)
	}
	defer file.Close()

	result := &File{
		Metadata: Metadata{
			Values: make(map[string]string),
		},
	}

	scanner := bufio.NewScanner(file)

	// G-code lines can occasionally be longer than Scanner's default limit.
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)

	lineNumber := 0
	var currentLayer *Layer

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())

		result.Lines = append(result.Lines, line)

		if strings.HasPrefix(line, ";") {
			parseMetadata(line, result)
		}

		layerNumber, isNewLayer := detectLayer(line, len(result.Layers))

		if isNewLayer {
			if currentLayer != nil {
				currentLayer.EndLine = lineNumber - 1
			}

			result.Layers = append(result.Layers, Layer{
				Number:    layerNumber,
				StartLine: lineNumber,
				EndLine:   lineNumber,
			})

			currentLayer = &result.Layers[len(result.Layers)-1]
		}

		if currentLayer != nil {
			if z, ok := parseZHeight(line); ok {
				currentLayer.ZHeightMM = z
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read gcode file: %w", err)
	}

	if currentLayer != nil {
		currentLayer.EndLine = lineNumber
	}

	return result, nil
}

func detectLayer(line string, currentCount int) (int, bool) {
	comment := strings.ToUpper(strings.TrimSpace(
		strings.TrimPrefix(strings.TrimSpace(line), ";"),
	))

	if strings.HasPrefix(comment, "LAYER:") {
		number, err := strconv.Atoi(
			strings.TrimSpace(comment[len("LAYER:"):]),
		)
		if err == nil {
			return number, true
		}
	}

	if comment == "LAYER_CHANGE" || comment == "CHANGE_LAYER" {
		return currentCount, true
	}

	return 0, false
}

func parseMetadata(line string, result *File) {
	comment := strings.TrimSpace(strings.TrimPrefix(line, ";"))

	separator := strings.IndexAny(comment, ":=")
	if separator < 0 {
		return
	}

	key := strings.ToLower(strings.TrimSpace(comment[:separator]))
	value := strings.TrimSpace(comment[separator+1:])

	if key == "" || value == "" {
		return
	}

	result.Metadata.Values[key] = value
}

func parseZHeight(line string) (float64, bool) {
	upper := strings.ToUpper(strings.TrimSpace(line))

	// Common formats: ;Z:0.2 and ;Z_HEIGHT:0.2
	var value string

	switch {
	case strings.HasPrefix(upper, ";Z:"):
		value = strings.TrimSpace(line[len(";Z:"):])

	case strings.HasPrefix(upper, ";Z_HEIGHT:"):
		value = strings.TrimSpace(line[len(";Z_HEIGHT:"):])

	default:
		return 0, false
	}

	z, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, false
	}

	return z, true
}
