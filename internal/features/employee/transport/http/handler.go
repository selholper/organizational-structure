package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"organizational-structure/internal/core/domain"
	"organizational-structure/internal/features/employee/service"
	"organizational-structure/internal/features/employee/transport/http/dto"

	"go.uber.org/zap"
)

type EmployeeService interface {
	Create(input service.CreateEmployeeInput) (*domain.Employee, error)
}

type Handler struct {
	service EmployeeService
	logger  *zap.Logger
}

func NewHandler(svc EmployeeService, logger *zap.Logger) *Handler {
	return &Handler{service: svc, logger: logger}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	deptID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		dto.WriteError(w, http.StatusBadRequest, "invalid department id")
		return
	}

	var req dto.CreateEmployeeRequest
	if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
		dto.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var hiredAt *time.Time
	if req.HiredAt != nil && *req.HiredAt != "" {
		var parsed time.Time
		parsed, err = time.Parse("2006-01-02", *req.HiredAt)
		if err != nil {
			dto.WriteError(w, http.StatusBadRequest, "invalid hired_at, expected format YYYY-MM-DD")
			return
		}
		hiredAt = &parsed
	}

	emp, err := h.service.Create(service.CreateEmployeeInput{
		DepartmentID: deptID,
		FullName:     req.FullName,
		Position:     req.Position,
		HiredAt:      hiredAt,
	})
	if err != nil {
		h.logger.Warn("failed to create employee", zap.Error(err))
		dto.HandleServiceError(w, err)
		return
	}

	dto.WriteJSON(w, http.StatusCreated, dto.NewEmployeeResponse(emp))
}
