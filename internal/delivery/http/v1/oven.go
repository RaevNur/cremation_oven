package v1

import (
	logs2 "cremation_oven/internal/dto/logs"
	"cremation_oven/internal/dto/oven"
	errors2 "cremation_oven/internal/pkg/errors"
	"cremation_oven/internal/pkg/parser"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// GetOvens
// @Summary Get ovens
// @Description Get current status of the crematorium ovens
// @Tags oven
// @Accept json
// @Produce json
// @Param limit query int false "Number of items to return"
// @Param offset query int false "Offset for pagination"
// @Success 200 {array} oven.Oven
// @Failure 500 {object} string
// @Router /api/v1/ovens [get]
func (h *Handler) GetOvens(w http.ResponseWriter, r *http.Request) {
	logger := h.logger.With(
		zap.String("request_id", r.Header.Get("X-Request-ID")),
		zap.String("method", r.Method),
		zap.String("path", r.URL.Path),
	)

	logger.Info("GetOvens called")

	limit := parser.ParseLimit(r.FormValue("limit"), 12)
	offset := parser.ParseOffset(r.FormValue("offset"))

	ovens, err := h.ovenService.GetOvens(r.Context(), oven.GetOvensRequest{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		logger.Error("GetOvens failed", zap.Error(err))
		writeResponse(w, "internal error", http.StatusInternalServerError)
		return
	}

	writeResponse(w, ovens, http.StatusOK)
}

// GetOvenByID
// @Summary Get oven by id
// @Description Get current status of the crematorium oven by id
// @Tags oven
// @Accept json
// @Produce json
// @Param id path int true "Oven ID"
// @Success 200 {object} oven.Oven
// @Failure 500 {object} string
// @Router /api/v1/ovens/{id} [get]
func (h *Handler) GetOvenByID(w http.ResponseWriter, r *http.Request) {
	logger := h.logger.With(
		zap.String("request_id", r.Header.Get("X-Request-ID")),
		zap.String("method", r.Method),
		zap.String("path", r.URL.Path),
	)

	logger.Info("GetOvenByID called")

	idRaw := chi.URLParam(r, "id")
	id, _ := strconv.ParseInt(idRaw, 10, 64)

	ovenByID, err := h.ovenService.GetOvenByID(r.Context(), int(id))
	if err != nil {
		logger.Error("GetOvenByID failed", zap.Error(err))
		writeResponse(w, "internal error", http.StatusInternalServerError)
		return
	}

	writeResponse(w, ovenByID, http.StatusOK)
}

// OvenOperation
// @Summary Start or stop oven operation
// @Description Start heating or stop current operation
// @Tags oven
// @Accept json
// @Produce json
// @Param request body oven.OperationRequest true "Operation request"
// @Success 200 {object} string
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /api/v1/oven/operation [post]
func (h *Handler) OvenOperation(w http.ResponseWriter, r *http.Request) {
	logger := h.logger.With(
		zap.String("request_id", r.Header.Get("X-Request-ID")),
		zap.String("method", r.Method),
		zap.String("path", r.URL.Path),
	)

	logger.Info("OvenOperation called")

	var req oven.OperationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("OvenOperation decode request body failed", zap.Error(err))
		writeResponse(w, "bad request", http.StatusBadRequest)
		return
	}

	if err := h.ovenService.StartOperation(r.Context(), &req); err != nil {
		var validationError errors2.ValidationError
		var actionError errors2.ActionError
		if errors.As(err, &validationError) {
			writeResponse(w, validationError.Error(), http.StatusBadRequest)
		} else if errors.As(err, &actionError) {
			writeResponse(w, actionError.Error(), http.StatusBadRequest)
		} else {
			writeResponse(w, "internal server error", http.StatusInternalServerError)
		}
		logger.Error("OvenOperation start failed", zap.Error(err))
		return
	}

	writeResponse(w, "success", http.StatusOK)
}

// GetLogs
// @Summary Get operation logs
// @Description Get filtered logs of oven operations
// @Tags logs
// @Accept json
// @Produce json
// @Param start_date query string false "Start date (RFC3339 format)"
// @Param end_date query string false "End date (RFC3339 format)"
// @Param level query string false "Log level (INFO, ERROR, WARN)"
// @Param event query string false "Event type"
// @Param limit query int false "Limit number of results"
// @Param offset query int false "Offset for pagination"
// @Success 200 {array} logs2.LogEntry
// @Failure 500 {object} string
// @Router /api/v1/logs [get]
func (h *Handler) GetLogs(w http.ResponseWriter, r *http.Request) {
	logger := h.logger.With(
		zap.String("request_id", r.Header.Get("X-Request-ID")),
		zap.String("method", r.Method),
		zap.String("path", r.URL.Path),
	)

	logger.Info("GetLogs called")

	req := &logs2.GetLogsRequest{}

	if startDate := r.FormValue("start_date"); startDate != "" {
		if t, err := time.Parse(time.RFC3339, startDate); err == nil {
			req.StartDate = &t
		}
	}

	if endDate := r.FormValue("end_date"); endDate != "" {
		if t, err := time.Parse(time.RFC3339, endDate); err == nil {
			req.EndDate = &t
		}
	}

	req.Level = r.FormValue("level")
	req.Event = r.FormValue("event")
	req.Limit = parser.ParseLimit(r.FormValue("limit"), 12)
	req.Offset = parser.ParseOffset(r.FormValue("offset"))

	logs, err := h.ovenService.GetLogs(r.Context(), req)
	if err != nil {
		logger.Error("GetLogs failed", zap.Error(err))
		writeResponse(w, "internal error", http.StatusInternalServerError)
		return
	}

	writeResponse(w, logs, http.StatusOK)
}

// CreateOven
// @Summary Create new oven
// @Description Create new crematorium oven
// @Tags oven
// @Accept json
// @Produce json
// @Success 200 {object} oven.Oven
// @Failure 500 {object} string
// @Router /api/v1/ovens/create [get]
func (h *Handler) CreateOven(w http.ResponseWriter, r *http.Request) {
	logger := h.logger.With(
		zap.String("request_id", r.Header.Get("X-Request-ID")),
		zap.String("method", r.Method),
		zap.String("path", r.URL.Path),
	)

	logger.Info("CreateOven called")

	createdOven, err := h.ovenService.CreateOven(r.Context())
	if err != nil {
		logger.Error("CreateOven failed", zap.Error(err))
		writeResponse(w, "internal error", http.StatusInternalServerError)
		return
	}

	writeResponse(w, createdOven, http.StatusOK)
}
