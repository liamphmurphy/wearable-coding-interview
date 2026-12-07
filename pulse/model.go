package main

import "time"

// Event types we know about.
const (
	TypeHeartRate = "heart_rate"
	TypeSteps     = "steps"
)

// Event is a single reading uploaded by a Pulse band. One JSON object per line.
type Event struct {
	EventID    string    `json:"event_id"` // unique per reading
	DeviceID   string    `json:"device_id"`
	UserID     string    `json:"user_id"`
	Type       string    `json:"type"`        // TypeHeartRate or TypeSteps
	Value      int       `json:"value"`       // bpm for heart_rate, step count for steps
	RecordedAt time.Time `json:"recorded_at"` // when the band took the reading
	ReceivedAt time.Time `json:"received_at"` // when our server received it
}

// Summary is one row of a user's activity history: a single minute.
type Summary struct {
	UserID       string    `json:"user_id"`
	Minute       time.Time `json:"minute"`         // start of the minute, UTC
	AvgHeartRate *float64  `json:"avg_heart_rate"` // nil if no valid heart-rate readings that minute
	Steps        int       `json:"steps"`
}

// Stats is printed at the end of a run so we can monitor feed health.
// Add whatever you think is useful.
type Stats struct {
	LinesRead int `json:"lines_read"`
	Skipped   int `json:"skipped"`
}
