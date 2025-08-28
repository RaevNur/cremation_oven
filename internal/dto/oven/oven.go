package oven

import (
	"cremation_oven/internal/entity/oven"
	errors2 "cremation_oven/internal/pkg/errors"
	"time"
)

type GetOvensRequest struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type OperationRequest struct {
	ID              int     `json:"id"`
	Action          string  `json:"action"`
	TargetTemp      float64 `json:"target_temperature,omitempty"`
	DurationMinutes int     `json:"duration_minutes,omitempty"`
}

func (r *OperationRequest) Validate() error {
	if r.Action != "start" && r.Action != "stop" {
		return errors2.ActionValidationError
	}

	if r.TargetTemp < 0 || r.TargetTemp > 100 {
		return errors2.TargetTempValidationError
	}

	if r.DurationMinutes < 0 || r.DurationMinutes > 1440 {
		return errors2.DurationMinutesValidationError
	}

	return nil
}

type Oven struct {
	ID            int       `json:"id"`
	Temperature   float64   `json:"temperature"`
	TargetTemp    float64   `json:"target_temperature"`
	Mode          oven.Mode `json:"mode"`
	RemainingTime int       `json:"remaining_time" `
	IsRunning     bool      `json:"is_running"`
	ErrorMessage  string    `json:"error_message"`
	CreatedAt     time.Time `json:"created_at"`
	LastUpdated   time.Time `json:"last_updated"`
}
