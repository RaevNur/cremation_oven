package sqlite

import (
	"context"
	"cremation_oven/internal/entity/logs"
	"cremation_oven/internal/entity/oven"
	"fmt"
	"strings"
)

func (r *Repository) GetOvens(ctx context.Context, request *oven.GetOvensRequest) ([]*oven.Oven, error) {
	query := `
		SELECT id, temperature, target_temp, mode, remaining_time, 
		       is_running, error_message, created_at, last_updated 
		FROM ovens WHERE 1=1
	`
	args := []interface{}{}

	if request.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, request.Limit)
	}
	if request.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, request.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ovens []*oven.Oven
	for rows.Next() {
		o := &oven.Oven{}
		err = rows.Scan(
			&o.ID, &o.Temperature, &o.TargetTemp,
			&o.Mode, &o.RemainingTime, &o.IsRunning,
			&o.ErrorMessage, &o.CreatedAt, &o.LastUpdated)
		if err != nil {
			return nil, err
		}
		ovens = append(ovens, o)
	}
	return ovens, nil
}

func (r *Repository) GetOvenByID(ctx context.Context, id int) (*oven.Oven, error) {
	o := &oven.Oven{}
	query := `
		SELECT id, temperature, target_temp, mode, remaining_time, 
		       is_running, error_message, created_at, last_updated 
		FROM ovens WHERE id = ?
	`
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&o.ID, &o.Temperature, &o.TargetTemp,
		&o.Mode, &o.RemainingTime, &o.IsRunning,
		&o.ErrorMessage, &o.CreatedAt, &o.LastUpdated,
	)
	return o, err
}

func (r *Repository) CreateOven(ctx context.Context) (int, error) {
	query := "INSERT INTO ovens DEFAULT VALUES"
	res, err := r.db.ExecContext(ctx, query)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func (r *Repository) UpdateOvenByID(ctx context.Context, id int, request *oven.UpdateOvensRequest) error {
	setClauses := []string{}
	args := []interface{}{}

	if request.Temperature != nil {
		setClauses = append(setClauses, "temperature = ?")
		args = append(args, *request.Temperature)
	}
	if request.TargetTemp != nil {
		setClauses = append(setClauses, "target_temp = ?")
		args = append(args, *request.TargetTemp)
	}
	if request.Mode != nil {
		setClauses = append(setClauses, "mode = ?")
		args = append(args, *request.Mode)
	}
	if request.RemainingTime != nil {
		setClauses = append(setClauses, "remaining_time = ?")
		args = append(args, *request.RemainingTime)
	}
	if request.IsRunning != nil {
		setClauses = append(setClauses, "is_running = ?")
		args = append(args, *request.IsRunning)
	}
	if request.ErrorMessage != nil {
		setClauses = append(setClauses, "error_message = ?")
		args = append(args, *request.ErrorMessage)
	}

	if len(setClauses) == 0 {
		return nil
	}

	setClauses = append(setClauses, "last_updated = CURRENT_TIMESTAMP")

	query := fmt.Sprintf("UPDATE ovens SET %s WHERE id = ?", strings.Join(setClauses, ", "))
	args = append(args, id)

	_, err := r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *Repository) CreateLogEntry(ctx context.Context, request *logs.CreateLogEntryRequest) error {
	query := `
		INSERT INTO logs (timestamp, level, event, message)
		VALUES (?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query, request.Timestamp, request.Level,
		request.Event, request.Message)
	return err
}

func (r *Repository) GetLogs(ctx context.Context, request *logs.GetLogsRequest) ([]*logs.LogEntry, error) {
	query := "SELECT id, timestamp, level, event, message FROM logs WHERE 1=1"
	args := []interface{}{}

	if request.StartDate != nil {
		query += " AND timestamp >= ?"
		args = append(args, request.StartDate)
	}
	if request.EndDate != nil {
		query += " AND timestamp <= ?"
		args = append(args, request.EndDate)
	}
	if request.Level != "" {
		query += " AND level = ?"
		args = append(args, request.Level)
	}
	if request.Event != "" {
		query += " AND event = ?"
		args = append(args, request.Event)
	}

	query += " ORDER BY timestamp DESC"

	if request.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, request.Limit)
	}
	if request.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, request.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var allLogs []*logs.LogEntry
	for rows.Next() {
		l := &logs.LogEntry{}
		err = rows.Scan(&l.ID, &l.Timestamp, &l.Level,
			&l.Event, &l.Message)
		if err != nil {
			return nil, err
		}
		allLogs = append(allLogs, l)
	}
	return allLogs, nil
}
