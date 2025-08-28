package logs

import "time"

type GetLogsRequest struct {
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
	Level     string     `json:"level"`
	Event     string     `json:"event"`
	Limit     int        `json:"limit"`
	Offset    int        `json:"offset"`
}

type LogEntry struct {
	ID        int       `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Level     string    `json:"level"`
	Event     string    `json:"event"`
	Message   string    `json:"message"`
}
