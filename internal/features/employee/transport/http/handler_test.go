package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"organizational-structure/internal/core/domain"
	"organizational-structure/internal/features/employee/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type stubService struct {
	created   *domain.Employee
	createErr error
}

func (s *stubService) Create(_ service.CreateEmployeeInput) (*domain.Employee, error) {
	if s.createErr != nil {
		return nil, s.createErr
	}
	return s.created, nil
}

func newTestServer(svc EmployeeService) *http.ServeMux {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(svc, zap.NewNop()))
	return mux
}

func TestCreateHandler_Success(t *testing.T) {
	svc := &stubService{created: &domain.Employee{ID: 1, DepartmentID: 1, FullName: "Иван Иванов", Position: "Engineer"}}
	mux := newTestServer(svc)

	body, _ := json.Marshal(map[string]any{"full_name": "Иван Иванов", "position": "Engineer", "hired_at": "2024-01-15"})
	req := httptest.NewRequest(http.MethodPost, "/departments/1/employees/", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, "Иван Иванов", resp["full_name"])
	assert.Equal(t, float64(1), resp["department_id"])
}

func TestCreateHandler_DepartmentNotFound(t *testing.T) {
	svc := &stubService{createErr: domain.ErrDepartmentNotFound}
	mux := newTestServer(svc)

	body, _ := json.Marshal(map[string]any{"full_name": "Иван Иванов", "position": "Engineer"})
	req := httptest.NewRequest(http.MethodPost, "/departments/999/employees/", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestCreateHandler_InvalidFullName(t *testing.T) {
	svc := &stubService{createErr: domain.ErrInvalidFullName}
	mux := newTestServer(svc)

	body, _ := json.Marshal(map[string]any{"full_name": "", "position": "Engineer"})
	req := httptest.NewRequest(http.MethodPost, "/departments/1/employees/", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCreateHandler_InvalidDepartmentID(t *testing.T) {
	svc := &stubService{}
	mux := newTestServer(svc)

	body, _ := json.Marshal(map[string]any{"full_name": "Иван Иванов", "position": "Engineer"})
	req := httptest.NewRequest(http.MethodPost, "/departments/abc/employees/", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCreateHandler_InvalidBody(t *testing.T) {
	svc := &stubService{}
	mux := newTestServer(svc)

	req := httptest.NewRequest(http.MethodPost, "/departments/1/employees/", bytes.NewReader([]byte("not json")))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCreateHandler_InvalidHiredAt(t *testing.T) {
	svc := &stubService{}
	mux := newTestServer(svc)

	body, _ := json.Marshal(map[string]any{"full_name": "Иван Иванов", "position": "Engineer", "hired_at": "15-01-2024"})
	req := httptest.NewRequest(http.MethodPost, "/departments/1/employees/", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
