package logs

import "time"

// LogEntry represents a log entry in the system
type LogEntry struct {
	ID        int
	Timestamp time.Time
	Level     string
	Event     string
	Message   string
}

type CreateLogEntryRequest struct {
	Timestamp time.Time
	Level     string
	Event     string
	Message   string
}

type GetLogsRequest struct {
	StartDate *time.Time
	EndDate   *time.Time
	Level     string
	Event     string
	Limit     int
	Offset    int
}
