package gcode

type File struct {
	Metadata Metadata
	Layers   []Layer
	Lines    []string
}

type Metadata struct {
	// Raw slicer metadata, keyed by the comment name.
	// Example: "layer_height" -> "0.2"
	Values map[string]string
}

type Layer struct {
	Number    int
	ZHeightMM float64
	StartLine int
	EndLine   int
}
