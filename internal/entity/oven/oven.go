package oven

import "time"

// Mode represents the operating mode of the oven
type Mode string

const (
	ModeStandby Mode = "standby"
	ModeHeating Mode = "heating"
	ModeCooling Mode = "cooling"
	ModeError   Mode = "error"
)

type Oven struct {
	ID            int
	Temperature   float64
	TargetTemp    float64
	Mode          Mode
	RemainingTime int
	IsRunning     bool
	ErrorMessage  string
	CreatedAt     time.Time
	LastUpdated   time.Time
}

type GetOvensRequest struct {
	Limit  int
	Offset int
}

type UpdateOvensRequest struct {
	Temperature   *float64
	TargetTemp    *float64
	Mode          *Mode
	RemainingTime *int
	IsRunning     *bool
	ErrorMessage  *string
}
