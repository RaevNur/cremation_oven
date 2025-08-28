package errors

type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string {
	return e.Message
}

var (
	ActionValidationError          = ValidationError{Message: "action must be either start or stop"}
	TargetTempValidationError      = ValidationError{Message: "target_temperature must be between 0 and 100"}
	DurationMinutesValidationError = ValidationError{Message: "duration_minutes must be between 0 and 1440"}
)

type ActionError struct {
	Message string
}

func (e ActionError) Error() string {
	return e.Message
}

var (
	OvenNotFound         = ActionError{Message: "oven not found"}
	OvenIsAlreadyRunning = ActionError{Message: "oven is already running"}
	OvenIsNotRunning     = ActionError{Message: "oven is not running"}
	OvenOverheat         = ActionError{Message: "oven overheat"}
)
