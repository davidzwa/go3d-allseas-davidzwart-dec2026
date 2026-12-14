package events

import "time"

// PrintUploaded is raised when a print job has been created from an uploaded
// file.
type PrintUploaded struct {
	JobID      string    `json:"job_id"`
	FileName   string    `json:"file_name"`
	OccurredAt time.Time `json:"occurred_at"`
}

func (e PrintUploaded) Name() string { return "PrintUploaded" }
