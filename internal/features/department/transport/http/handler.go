package http

import (
	"encoding/json"
	"net/http"
	"organizational-structure/internal/core/domain"
	"organizational-structure/internal/features/department/service"
	"organizational-structure/internal/features/department/transport/http/dto"
	"strconv"

	"go.uber.org/zap"
)

type DepartmentService interface {
	Create(input service.CreateDepartmentInput) (*domain.Department, error)
	Get(input service.GetDepartmentInput) (*service.DepartmentTree, error)
	Update(input service.UpdateDepartmentInput) (*domain.Department, error)
	Delete(input service.DeleteDepartmentInput) error
}

type Handler struct {
	service DepartmentService
	logger  *zap.Logger
}

func NewHandler(svc DepartmentService, logger *zap.Logger) *Handler {
	return &Handler{service: svc, logger: logger}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		dto.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	dept, err := h.service.Create(service.CreateDepartmentInput{
		Name:     req.Name,
		ParentID: req.ParentID,
	})
	if err != nil {
		h.logger.Warn("failed to create department", zap.Error(err))
		dto.HandleServiceError(w, err)
		return
	}

	dto.WriteJSON(w, http.StatusCreated, dto.NewDepartmentResponse(dept))
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		dto.WriteError(w, http.StatusBadRequest, "invalid department id")
		return
	}

	depth := 1
	if d := r.URL.Query().Get("depth"); d != "" {
		var parsed int
		parsed, err = strconv.Atoi(d)
		if err != nil {
			dto.WriteError(w, http.StatusBadRequest, "invalid depth")
			return
		}
		depth = parsed
	}

	includeEmployees := true
	if ie := r.URL.Query().Get("include_employees"); ie != "" {
		var parsed bool
		parsed, err = strconv.ParseBool(ie)
		if err != nil {
			dto.WriteError(w, http.StatusBadRequest, "invalid include_employees")
			return
		}
		includeEmployees = parsed
	}

	tree, err := h.service.Get(service.GetDepartmentInput{
		ID:               id,
		Depth:            depth,
		IncludeEmployees: includeEmployees,
	})
	if err != nil {
		h.logger.Warn("failed to get department", zap.Error(err))
		dto.HandleServiceError(w, err)
		return
	}

	dto.WriteJSON(w, http.StatusOK, dto.NewDepartmentTreeResponse(tree, includeEmployees))
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		dto.WriteError(w, http.StatusBadRequest, "invalid department id")
		return
	}

	var raw map[string]json.RawMessage
	if err = json.NewDecoder(r.Body).Decode(&raw); err != nil {
		dto.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	input := service.UpdateDepartmentInput{ID: id}

	if nameRaw, ok := raw["name"]; ok {
		var name string
		if err = json.Unmarshal(nameRaw, &name); err != nil {
			dto.WriteError(w, http.StatusBadRequest, "invalid name")
			return
		}
		input.Name = &name
	}

	if parentRaw, ok := raw["parent_id"]; ok {
		input.SetParent = true
		var parentID *int
		if err = json.Unmarshal(parentRaw, &parentID); err != nil {
			dto.WriteError(w, http.StatusBadRequest, "invalid parent_id")
			return
		}
		input.ParentID = parentID
	}

	dept, err := h.service.Update(input)
	if err != nil {
		h.logger.Warn("failed to update department", zap.Error(err))
		dto.HandleServiceError(w, err)
		return
	}

	dto.WriteJSON(w, http.StatusOK, dto.NewDepartmentResponse(dept))
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		dto.WriteError(w, http.StatusBadRequest, "invalid department id")
		return
	}

	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = service.DeleteModeCascade
	}

	input := service.DeleteDepartmentInput{
		ID:   id,
		Mode: mode,
	}

	if reassignTo := r.URL.Query().Get("reassign_to_department_id"); reassignTo != "" {
		var parsed int
		parsed, err = strconv.Atoi(reassignTo)
		if err != nil {
			dto.WriteError(w, http.StatusBadRequest, "invalid reassign_to_department_id")
			return
		}
		input.ReassignToDepartmentID = &parsed
	}

	if err = h.service.Delete(input); err != nil {
		h.logger.Warn("failed to delete department", zap.Error(err))
		dto.HandleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseID(s string) (int, error) {
	return strconv.Atoi(s)
}
