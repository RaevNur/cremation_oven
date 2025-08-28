package v1

import (
	"context"
	logs2 "cremation_oven/internal/dto/logs"
	dtoOven "cremation_oven/internal/dto/oven"
)

type ovenService interface {
	GetOvens(ctx context.Context, request dtoOven.GetOvensRequest) ([]*dtoOven.Oven, error)
	GetOvenByID(ctx context.Context, id int) (*dtoOven.Oven, error)
	CreateOven(ctx context.Context) (*dtoOven.Oven, error)
	StartOperation(ctx context.Context, req *dtoOven.OperationRequest) error
	GetLogs(ctx context.Context, request *logs2.GetLogsRequest) ([]*logs2.LogEntry, error)
}
