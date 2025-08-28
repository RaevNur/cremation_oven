package oven

import (
	"context"
	"cremation_oven/internal/entity/logs"
	"cremation_oven/internal/entity/oven"
)

type repository interface {
	GetOvens(ctx context.Context, request *oven.GetOvensRequest) ([]*oven.Oven, error)
	GetOvenByID(ctx context.Context, id int) (*oven.Oven, error)
	CreateOven(ctx context.Context) (int, error)
	UpdateOvenByID(ctx context.Context, id int, request *oven.UpdateOvensRequest) error
	CreateLogEntry(ctx context.Context, request *logs.CreateLogEntryRequest) error
	GetLogs(ctx context.Context, request *logs.GetLogsRequest) ([]*logs.LogEntry, error)
}
