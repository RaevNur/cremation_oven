package oven

import (
	"context"
	logs2 "cremation_oven/internal/dto/logs"
	dtoOven "cremation_oven/internal/dto/oven"
	"cremation_oven/internal/entity/logs"
	"cremation_oven/internal/entity/oven"
	errors2 "cremation_oven/internal/pkg/errors"
	"errors"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"
)

type Service struct {
	logger      *zap.Logger
	repository  repository
	mu          sync.RWMutex
	ovensMu     map[int]sync.Mutex
	ovensStopCh map[int]chan struct{}
}

func NewOvenService(logger *zap.Logger, repository repository) *Service {
	return &Service{
		logger:      logger,
		repository:  repository,
		ovensMu:     make(map[int]sync.Mutex),
		ovensStopCh: make(map[int]chan struct{}),
	}
}

func (s *Service) Initialize(ctx context.Context) error {
	ovens, err := s.repository.GetOvens(ctx, &oven.GetOvensRequest{})
	if err != nil {
		s.logger.Error("error getting ovens", zap.Error(err))
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, o := range ovens {
		s.ovensMu[o.ID] = sync.Mutex{}
		s.ovensStopCh[o.ID] = make(chan struct{})
	}

	return nil
}

func (s *Service) GetOvens(ctx context.Context, request dtoOven.GetOvensRequest) ([]*dtoOven.Oven, error) {
	req := oven.GetOvensRequest{
		Limit:  request.Limit,
		Offset: request.Offset,
	}

	ovens, err := s.repository.GetOvens(ctx, &req)
	if err != nil {
		s.logger.Error("error getting ovens", zap.Error(err))
		return nil, err
	}

	res := make([]*dtoOven.Oven, 0, len(ovens))
	for _, o := range ovens {
		res = append(res, &dtoOven.Oven{
			ID:            o.ID,
			Temperature:   o.Temperature,
			TargetTemp:    o.TargetTemp,
			Mode:          o.Mode,
			RemainingTime: o.RemainingTime,
			IsRunning:     o.IsRunning,
			ErrorMessage:  o.ErrorMessage,
			CreatedAt:     o.CreatedAt,
			LastUpdated:   o.LastUpdated,
		})
	}

	return res, nil
}

func (s *Service) GetOvenByID(ctx context.Context, id int) (*dtoOven.Oven, error) {
	o, err := s.repository.GetOvenByID(ctx, id)
	if err != nil {
		s.logger.Error("error getting oven", zap.Error(err))
		return nil, err
	}

	return &dtoOven.Oven{
		ID:            o.ID,
		Temperature:   o.Temperature,
		TargetTemp:    o.TargetTemp,
		Mode:          o.Mode,
		RemainingTime: o.RemainingTime,
		IsRunning:     o.IsRunning,
		ErrorMessage:  o.ErrorMessage,
		CreatedAt:     o.CreatedAt,
		LastUpdated:   o.LastUpdated,
	}, nil
}

func (s *Service) CreateOven(ctx context.Context) (*dtoOven.Oven, error) {
	id, err := s.repository.CreateOven(ctx)
	if err != nil {
		s.logger.Error("error creating oven", zap.Error(err))
		return nil, err
	}

	s.mu.Lock()
	s.ovensMu[id] = sync.Mutex{}
	s.ovensStopCh[id] = make(chan struct{})
	s.mu.Unlock()

	o, err := s.repository.GetOvenByID(ctx, id)
	if err != nil {
		s.logger.Error("error getting oven", zap.Error(err))
		return nil, err
	}

	return &dtoOven.Oven{
		ID:            o.ID,
		Temperature:   o.Temperature,
		TargetTemp:    o.TargetTemp,
		Mode:          o.Mode,
		RemainingTime: o.RemainingTime,
		IsRunning:     o.IsRunning,
		ErrorMessage:  o.ErrorMessage,
		CreatedAt:     o.CreatedAt,
		LastUpdated:   o.LastUpdated,
	}, nil
}

func (s *Service) StartOperation(ctx context.Context, req *dtoOven.OperationRequest) error {
	if err := req.Validate(); err != nil {
		s.logger.Warn("Validation error", zap.Error(err), zap.Any("request", req))
		return err
	}

	s.mu.RLock()
	ovenMu, exists := s.ovensMu[req.ID]
	if !exists {
		s.mu.RUnlock()
		return errors2.OvenNotFound
	}

	ovenStopCh := s.ovensStopCh[req.ID]
	s.mu.RUnlock()

	ovenMu.Lock()
	defer ovenMu.Unlock()

	curOven, err := s.repository.GetOvenByID(ctx, req.ID)
	if err != nil {
		s.logger.Error("repository.GetOvenByID error", zap.Error(err), zap.Int("oven_id", req.ID))
		return fmt.Errorf("repository.GetOvenByID: %w", err)
	}

	request := &oven.UpdateOvensRequest{}
	if req.Action == "start" {
		if curOven.IsRunning {
			return errors2.OvenIsAlreadyRunning
		}

		request.TargetTemp = &req.TargetTemp
		mode := oven.ModeHeating
		request.Mode = &mode
		running := true
		request.IsRunning = &running
		remainingTime := req.DurationMinutes * 60
		request.RemainingTime = &remainingTime
		errorMsg := ""
		request.ErrorMessage = &errorMsg

		go s.simulateOperation(req.ID, req.DurationMinutes, ovenStopCh)

		s.logEvent("INFO", "operation_start", fmt.Sprintf("oven-id %d Started heating to %.1f°C for %d minutes",
			req.ID, req.TargetTemp, req.DurationMinutes))

	} else if req.Action == "stop" {
		if !curOven.IsRunning {
			return errors2.OvenIsNotRunning
		}

		mode := oven.ModeCooling
		request.Mode = &mode
		running := false
		request.IsRunning = &running
		remainingTime := 0
		request.RemainingTime = &remainingTime

		select {
		case ovenStopCh <- struct{}{}:
		default:
		}

		s.logEvent("INFO", "operation_stop", fmt.Sprintf("oven-id %d Operation stopped manually", req.ID))
	}

	return s.repository.UpdateOvenByID(ctx, req.ID, request)
}

func (s *Service) simulateOperation(id int, durationMinutes int, ovenChan chan struct{}) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	duration := time.Duration(durationMinutes) * time.Minute
	startTime := time.Now()

	for {
		select {
		case <-ovenChan:
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			err := s.startCooling(ctx, id)
			if err != nil {
				s.logger.Error("error starting cooling", zap.Error(err))
			}

			cancel()
			return
		case <-ticker.C:
			elapsed := time.Since(startTime)
			if elapsed >= duration {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				err := s.completeOperation(ctx, id)
				if err != nil {
					s.logger.Error("error completing operation", zap.Error(err))
				}

				cancel()
				return
			}

			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			err := s.updateSimulation(ctx, id, elapsed, duration)
			if err != nil {
				if errors.Is(err, errors2.OvenNotFound) || errors.Is(err, errors2.OvenOverheat) {
					cancel()
					return
				}

				s.logger.Error("error updating simulation", zap.Error(err))
				cancel()
				return
			}
			cancel()
		}
	}
}

func (s *Service) updateSimulation(ctx context.Context, id int, elapsed, total time.Duration) error {
	s.mu.RLock()
	ovenMu, exists := s.ovensMu[id]
	if !exists {
		s.mu.RUnlock()
		return errors2.OvenNotFound
	}
	s.mu.RUnlock()

	ovenMu.Lock()
	defer ovenMu.Unlock()

	curOven, err := s.repository.GetOvenByID(ctx, id)
	if err != nil {
		s.logger.Error("repository.GetOvenByID error", zap.Error(err), zap.Int("oven_id", id))
		return fmt.Errorf("repository.GetOvenByID: %w", err)
	}

	// Simulate temperature increase
	progress := float64(elapsed) / float64(total)
	if progress > 1 {
		progress = 1
	}

	request := &oven.UpdateOvensRequest{}
	currentTemp := 20.0 + (curOven.TargetTemp-20.0)*progress
	request.Temperature = &currentTemp
	remainingTime := int((total - elapsed).Seconds())
	request.RemainingTime = &remainingTime

	// Check for overheat simulation (10% chance every update)
	if currentTemp > curOven.TargetTemp*1.1 {
		mode := oven.ModeError
		request.Mode = &mode
		errorMsg := "Overheat detected"
		request.ErrorMessage = &errorMsg
		running := false
		request.IsRunning = &running
		s.logEvent("ERROR", "overheat", fmt.Sprintf("oven_id %d Temperature exceeded safe limits", id))
		s.logger.Warn("oven overheated", zap.Int("oven_id", id))
		return errors2.OvenOverheat
	}

	return s.repository.UpdateOvenByID(ctx, id, request)
}

func (s *Service) completeOperation(ctx context.Context, id int) error {
	s.mu.RLock()
	ovenMu, exists := s.ovensMu[id]
	if !exists {
		s.mu.RUnlock()
		return errors2.OvenNotFound
	}
	s.mu.RUnlock()

	ovenMu.Lock()
	request := &oven.UpdateOvensRequest{}
	running := false
	request.IsRunning = &running

	err := s.repository.UpdateOvenByID(ctx, id, request)
	if err != nil {
		ovenMu.Unlock()
		s.logger.Error("repository.UpdateOvenByID error", zap.Error(err))
		return err
	}
	ovenMu.Unlock()

	s.logEvent("INFO", "operation_complete", fmt.Sprintf("oven-id %d Heating phase completed, starting cooling", id))
	err = s.startCooling(ctx, id)
	if err != nil {
		s.logger.Error("startCooling error", zap.Error(err))
		return err
	}

	return nil
}

func (s *Service) startCooling(ctx context.Context, id int) error {
	s.mu.RLock()
	ovenMu, exists := s.ovensMu[id]
	if !exists {
		s.mu.RUnlock()
		return errors2.OvenNotFound
	}
	s.mu.RUnlock()

	ovenMu.Lock()
	request := &oven.UpdateOvensRequest{}
	mode := oven.ModeCooling
	request.Mode = &mode
	running := false
	request.IsRunning = &running
	remainingTime := 0
	request.RemainingTime = &remainingTime

	err := s.repository.UpdateOvenByID(ctx, id, request)
	if err != nil {
		ovenMu.Unlock()
		s.logger.Error("repository.UpdateOvenByID error", zap.Error(err))
		return err
	}
	ovenMu.Unlock()

	// Simulate cooling process
	go s.simulateCooling(id)

	return nil
}

func (s *Service) simulateCooling(id int) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	s.mu.RLock()
	ovenMu, exists := s.ovensMu[id]
	if !exists {
		s.mu.RUnlock()
		return
	}
	s.mu.RUnlock()

	for {
		select {
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

			ovenMu.Lock()
			o, err := s.repository.GetOvenByID(ctx, id)
			if err != nil {
				ovenMu.Unlock()
				cancel()
				s.logger.Error("repository.GetOvenByID error", zap.Error(err))
				return
			}

			request := &oven.UpdateOvensRequest{}
			if o.Temperature <= 25 {
				mode := oven.ModeStandby
				request.Mode = &mode
				temp := 20.0
				request.Temperature = &temp
				s.logEvent("INFO", "cooling_complete", fmt.Sprintf("oven-id %d Oven cooled down to safe temperature", id))
			} else {
				temp := o.Temperature * 0.95
				request.Temperature = &temp
			}

			err = s.repository.UpdateOvenByID(ctx, id, request)
			if err != nil {
				s.logger.Error("repository.UpdateOvenByID error", zap.Error(err))
			}

			ovenMu.Unlock()
			cancel()
		}
	}
}

func (s *Service) logEvent(level, event, message string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	logEntry := &logs.CreateLogEntryRequest{
		Timestamp: time.Now(),
		Level:     level,
		Event:     event,
		Message:   message,
	}

	err := s.repository.CreateLogEntry(ctx, logEntry)
	if err != nil {
		s.logger.Error("repository.CreateLogEntry error", zap.Error(err))
	}
}

func (s *Service) GetLogs(ctx context.Context, request *logs2.GetLogsRequest) ([]*logs2.LogEntry, error) {
	req := logs.GetLogsRequest{
		StartDate: request.StartDate,
		EndDate:   request.EndDate,
		Level:     request.Level,
		Event:     request.Event,
		Limit:     request.Limit,
		Offset:    request.Offset,
	}

	logEntries, err := s.repository.GetLogs(ctx, &req)
	if err != nil {
		s.logger.Error("repository.GetLogs error", zap.Error(err))
		return nil, err
	}

	res := make([]*logs2.LogEntry, 0, len(logEntries))
	for _, log := range logEntries {
		res = append(res, &logs2.LogEntry{
			ID:        log.ID,
			Timestamp: log.Timestamp,
			Level:     log.Level,
			Event:     log.Event,
			Message:   log.Message,
		})
	}

	return res, nil
}
