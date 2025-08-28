package sqlite

import (
	"context"
	logs2 "cremation_oven/internal/entity/logs"
	"cremation_oven/internal/entity/oven"
	"testing"
	"time"
)

func TestSQLiteStorage_CreateAndInitialize(t *testing.T) {
	storage, err := NewRepository(":memory:")
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	defer storage.Close()

	id, err := storage.CreateOven(context.Background())
	if err != nil {
		t.Fatalf("Failed to create oven: %v", err)
	}

	// Test that id is 1
	if id != 1 {
		t.Fatalf("Unexpected id %d", id)
	}

	// Test that default status is created
	oven1, err := storage.GetOvenByID(context.Background(), id)
	if err != nil {
		t.Fatalf("Failed to get oven: %v", err)
	}

	if oven1.Mode != oven.ModeStandby {
		t.Errorf("Expected initial mode %v, got %v", oven.ModeStandby, oven1.Mode)
	}

	if oven1.Temperature != 20.0 {
		t.Errorf("Expected initial temperature 20.0, got %v", oven1.Temperature)
	}
}

func ptr[T any](v T) *T {
	return &v
}

func TestSQLiteStorage_UpdateOvenStatus(t *testing.T) {
	storage, err := NewRepository(":memory:")
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	defer storage.Close()

	id, err := storage.CreateOven(context.Background())
	if err != nil {
		t.Fatalf("Failed to create oven: %v", err)
	}

	req := &oven.UpdateOvensRequest{
		Temperature: ptr(50.0),
		TargetTemp:  ptr(100.0),
		Mode:        ptr(oven.ModeHeating),
		IsRunning:   ptr(true),
	}

	err = storage.UpdateOvenByID(context.Background(), id, req)
	if err != nil {
		t.Fatalf("Failed to update status: %v", err)
	}

	// Verify update
	updatedOven, err := storage.GetOvenByID(context.Background(), id)
	if err != nil {
		t.Fatalf("Failed to get updated status: %v", err)
	}

	if updatedOven.Temperature != 50.0 {
		t.Errorf("Expected temperature 50.0, got %v", updatedOven.Temperature)
	}

	if updatedOven.Mode != oven.ModeHeating {
		t.Errorf("Expected mode %v, got %v", oven.ModeHeating, updatedOven.Mode)
	}

	if !updatedOven.IsRunning {
		t.Error("Expected oven to be running")
	}

	if updatedOven.TargetTemp != 100.0 {
		t.Errorf("Expected target temp 100.0, got %v", updatedOven.TargetTemp)
	}
}

func TestSQLiteStorage_LogEntry(t *testing.T) {
	storage, err := NewRepository(":memory:")
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	defer storage.Close()

	// Add log entry
	logEntry := &logs2.CreateLogEntryRequest{
		Timestamp: time.Now(),
		Level:     "INFO",
		Event:     "test_event",
		Message:   "Test message",
	}

	err = storage.CreateLogEntry(context.Background(), logEntry)
	if err != nil {
		t.Fatalf("Failed to add log entry: %v", err)
	}

	// Get logs
	filter := &logs2.GetLogsRequest{
		Limit: 10,
	}

	logs, err := storage.GetLogs(context.Background(), filter)
	if err != nil {
		t.Fatalf("Failed to get logs: %v", err)
	}

	if len(logs) == 0 {
		t.Fatal("Expected at least one log entry")
	}

	log := logs[0]
	if log.Level != "INFO" {
		t.Errorf("Expected level INFO, got %v", log.Level)
	}

	if log.Event != "test_event" {
		t.Errorf("Expected event test_event, got %v", log.Event)
	}

	if log.Message != "Test message" {
		t.Errorf("Expected message 'Test message', got %v", log.Message)
	}
}

func TestSQLiteStorage_LogFiltering(t *testing.T) {
	storage, err := NewRepository(":memory:")
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	defer storage.Close()

	// Add multiple log entries
	logs := []*logs2.CreateLogEntryRequest{
		{
			Timestamp: time.Now().Add(-2 * time.Hour),
			Level:     "INFO",
			Event:     "operation_start",
			Message:   "Started operation",
		},
		{
			Timestamp: time.Now().Add(-1 * time.Hour),
			Level:     "ERROR",
			Event:     "overheat",
			Message:   "Temperature exceeded limits",
		},
		{
			Timestamp: time.Now(),
			Level:     "INFO",
			Event:     "operation_stop",
			Message:   "Stopped operation",
		},
	}

	for _, log := range logs {
		err = storage.CreateLogEntry(context.Background(), log)
		if err != nil {
			t.Fatalf("Failed to add log entry: %v", err)
		}
	}

	// Test level filtering
	filter := &logs2.GetLogsRequest{
		Level: "ERROR",
	}

	filteredLogs, err := storage.GetLogs(context.Background(), filter)
	if err != nil {
		t.Fatalf("Failed to get filtered logs: %v", err)
	}

	if len(filteredLogs) != 1 {
		t.Errorf("Expected 1 ERROR log, got %d", len(filteredLogs))
	}

	if filteredLogs[0].Level != "ERROR" {
		t.Errorf("Expected ERROR level, got %v", filteredLogs[0].Level)
	}

	// Test event filtering
	filter = &logs2.GetLogsRequest{
		Event: "operation_start",
	}

	filteredLogs, err = storage.GetLogs(context.Background(), filter)
	if err != nil {
		t.Fatalf("Failed to get event filtered logs: %v", err)
	}

	if len(filteredLogs) != 1 {
		t.Errorf("Expected 1 operation_start log, got %d", len(filteredLogs))
	}

	// Test limit
	filter = &logs2.GetLogsRequest{
		Limit: 2,
	}

	filteredLogs, err = storage.GetLogs(context.Background(), filter)
	if err != nil {
		t.Fatalf("Failed to get limited logs: %v", err)
	}

	if len(filteredLogs) > 2 {
		t.Errorf("Expected at most 2 logs, got %d", len(filteredLogs))
	}
}
