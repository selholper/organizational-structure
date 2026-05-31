package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"organizational-structure/internal/core/domain"
	"organizational-structure/internal/features/department/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type stubService struct {
	created   *domain.Department
	createErr error
	deleteErr error
}

func (s *stubService) Create(_ service.CreateDepartmentInput) (*domain.Department, error) {
	if s.createErr != nil {
		return nil, s.createErr
	}
	return s.created, nil
}

func (s *stubService) Get(_ service.GetDepartmentInput) (*service.DepartmentTree, error) {
	return &service.DepartmentTree{Department: s.created}, nil
}

func (s *stubService) Update(_ service.UpdateDepartmentInput) (*domain.Department, error) {
	return s.created, nil
}

func (s *stubService) Delete(_ service.DeleteDepartmentInput) error {
	return s.deleteErr
}

func newTestServer(svc DepartmentService) *http.ServeMux {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(svc, zap.NewNop()))
	return mux
}

func TestCreateHandler_Success(t *testing.T) {
	svc := &stubService{created: &domain.Department{ID: 1, Name: "Backend"}}
	mux := newTestServer(svc)

	body, _ := json.Marshal(map[string]any{"name": "Backend"})
	req := httptest.NewRequest(http.MethodPost, "/departments/", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, "Backend", resp["name"])
}

func TestCreateHandler_DuplicateConflict(t *testing.T) {
	svc := &stubService{createErr: domain.ErrDuplicateName}
	mux := newTestServer(svc)

	body, _ := json.Marshal(map[string]any{"name": "Backend"})
	req := httptest.NewRequest(http.MethodPost, "/departments/", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusConflict, rec.Code)
}

func TestCreateHandler_InvalidBody(t *testing.T) {
	svc := &stubService{}
	mux := newTestServer(svc)

	req := httptest.NewRequest(http.MethodPost, "/departments/", bytes.NewReader([]byte("not json")))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestDeleteHandler_NoContent(t *testing.T) {
	svc := &stubService{}
	mux := newTestServer(svc)

	req := httptest.NewRequest(http.MethodDelete, "/departments/1?mode=cascade", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
}
