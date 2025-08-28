package oven

import (
	"context"
	logs2 "cremation_oven/internal/dto/logs"
	"cremation_oven/internal/dto/oven"
	oven2 "cremation_oven/internal/entity/oven"
	"cremation_oven/internal/repository/sqlite"
	"testing"
	"time"

	"go.uber.org/zap"
)

func setupTestStorage(t *testing.T) *sqlite.Repository {
	storage, err := sqlite.NewRepository(":memory:")
	if err != nil {
		t.Fatal("Failed to create test storage:", err)
	}
	return storage
}

func createOven(t *testing.T, s *Service) {
	_, err := s.CreateOven(context.Background())
	if err != nil {
		t.Fatal(err)
	}
}

func TestOvenService_StartOperation(t *testing.T) {
	store := setupTestStorage(t)
	defer store.Close()

	service := NewOvenService(zap.L(), store)
	err := service.Initialize(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		createOven(t, service)
	}

	tests := []struct {
		name    string
		req     *oven.OperationRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid start operation",
			req: &oven.OperationRequest{
				ID:              1,
				Action:          "start",
				TargetTemp:      100.0,
				DurationMinutes: 90,
			},
			wantErr: false,
		},
		{
			name: "invalid temperature too low",
			req: &oven.OperationRequest{
				ID:              2,
				Action:          "start",
				TargetTemp:      -100.0,
				DurationMinutes: 90,
			},
			wantErr: true,
			errMsg:  "target_temperature must be between 0 and 100",
		},
		{
			name: "invalid temperature too high",
			req: &oven.OperationRequest{
				ID:              2,
				Action:          "start",
				TargetTemp:      110.0,
				DurationMinutes: 90,
			},
			wantErr: true,
			errMsg:  "target_temperature must be between 0 and 100",
		},
		{
			name: "stop operation when not running",
			req: &oven.OperationRequest{
				ID:     2,
				Action: "stop",
			},
			wantErr: true,
			errMsg:  "oven is not running",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.StartOperation(context.Background(), tt.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("StartOperation() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err.Error() != tt.errMsg {
				t.Errorf("StartOperation() error message = %v, want %v", err.Error(), tt.errMsg)
			}
		})
	}
}

func TestOvenService_GetOven(t *testing.T) {
	store := setupTestStorage(t)
	defer store.Close()

	service := NewOvenService(zap.L(), store)
	err := service.Initialize(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		createOven(t, service)
	}

	oven, err := service.GetOvenByID(context.Background(), 1)
	if err != nil {
		t.Errorf("GetOvenByID() error = %v", err)
		return
	}

	if oven.Mode != oven2.ModeStandby {
		t.Errorf("Expected mode %v, got %v", oven2.ModeStandby, oven.Mode)
	}

	if oven.Temperature != 20.0 {
		t.Errorf("Expected temperature 20.0, got %v", oven.Temperature)
	}

	if oven.IsRunning {
		t.Error("Expected oven to not be running initially")
	}
}

func TestOvenService_StartThenStop(t *testing.T) {
	store := setupTestStorage(t)
	defer store.Close()

	service := NewOvenService(zap.L(), store)
	err := service.Initialize(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	createOven(t, service)

	// Start operation
	startReq := &oven.OperationRequest{
		ID:              1,
		Action:          "start",
		TargetTemp:      100.0,
		DurationMinutes: 90,
	}

	err = service.StartOperation(context.Background(), startReq)
	if err != nil {
		t.Fatalf("Failed to start operation: %v", err)
	}

	// Check status after start
	oven1, err := service.GetOvenByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("Failed to get oven: %v", err)
	}

	if oven1.Mode != oven2.ModeHeating {
		t.Errorf("Expected mode %v after start, got %v", oven2.ModeHeating, oven1.Mode)
	}

	if !oven1.IsRunning {
		t.Error("Expected oven to be running after start")
	}

	// Stop operation
	stopReq := &oven.OperationRequest{
		ID:     1,
		Action: "stop",
	}

	err = service.StartOperation(context.Background(), stopReq)
	if err != nil {
		t.Fatalf("Failed to stop operation: %v", err)
	}

	// Check status after stop
	oven1, err = service.GetOvenByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("Failed to get oven after stop: %v", err)
	}

	if oven1.Mode != oven2.ModeCooling {
		t.Errorf("Expected mode %v after stop, got %v", oven2.ModeCooling, oven1.Mode)
	}

	if oven1.IsRunning {
		t.Error("Expected oven to not be running after stop")
	}
}

func TestOvenService_Logging(t *testing.T) {
	store := setupTestStorage(t)
	defer store.Close()

	service := NewOvenService(zap.L(), store)
	err := service.Initialize(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	createOven(t, service)

	// Start operation to generate logs
	startReq := &oven.OperationRequest{
		ID:              1,
		Action:          "start",
		TargetTemp:      100.0,
		DurationMinutes: 90,
	}

	err = service.StartOperation(context.Background(), startReq)
	if err != nil {
		t.Fatalf("Failed to start operation: %v", err)
	}

	// Wait a bit for log to be written
	time.Sleep(100 * time.Millisecond)

	// Get logs
	filter := &logs2.GetLogsRequest{
		Limit: 10,
	}

	logs, err := service.GetLogs(context.Background(), filter)
	if err != nil {
		t.Fatalf("Failed to get logs: %v", err)
	}

	if len(logs) == 0 {
		t.Error("Expected at least one log entry")
	}

	// Check that we have a start operation log
	found := false
	for _, log := range logs {
		if log.Event == "operation_start" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find operation_start log entry")
	}
}
