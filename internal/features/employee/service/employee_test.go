package service

import (
	"testing"
	"time"

	"organizational-structure/internal/core/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreate_Success(t *testing.T) {
	repo := newMockEmployeeRepo()
	deptRepo := newMockDepartmentChecker(1)
	svc := NewEmployeeService(repo, deptRepo)

	hiredAt := time.Now()
	emp, err := svc.Create(CreateEmployeeInput{
		DepartmentID: 1,
		FullName:     " Ivan Ivanov ",
		Position:     "Engineer ",
		HiredAt:      &hiredAt,
	})

	require.NoError(t, err)
	assert.Equal(t, "Ivan Ivanov", emp.FullName)
	assert.Equal(t, "Engineer", emp.Position)
	assert.Equal(t, 1, emp.ID)
	assert.Equal(t, 1, emp.DepartmentID)
	assert.Equal(t, &hiredAt, emp.HiredAt)
}

func TestCreate_EmptyFullName(t *testing.T) {
	repo := newMockEmployeeRepo()
	deptRepo := newMockDepartmentChecker(1)
	svc := NewEmployeeService(repo, deptRepo)

	_, err := svc.Create(CreateEmployeeInput{
		DepartmentID: 1,
		FullName:     "  ",
		Position:     "Engineer",
	})

	assert.ErrorIs(t, err, domain.ErrInvalidFullName)
}

func TestCreate_EmptyPosition(t *testing.T) {
	repo := newMockEmployeeRepo()
	deptRepo := newMockDepartmentChecker(1)
	svc := NewEmployeeService(repo, deptRepo)

	_, err := svc.Create(CreateEmployeeInput{
		DepartmentID: 1,
		FullName:     "Ivan Ivanov",
		Position:     "  ",
	})

	assert.ErrorIs(t, err, domain.ErrInvalidPosition)
}

func TestCreate_DepartmentNotFound(t *testing.T) {
	repo := newMockEmployeeRepo()
	deptRepo := newMockDepartmentChecker()
	svc := NewEmployeeService(repo, deptRepo)

	_, err := svc.Create(CreateEmployeeInput{
		DepartmentID: 999,
		FullName:     "Ivan Ivanov",
		Position:     "Engineer",
	})

	assert.ErrorIs(t, err, domain.ErrDepartmentNotFound)
}

func TestCreate_WithoutHiredAt(t *testing.T) {
	repo := newMockEmployeeRepo()
	deptRepo := newMockDepartmentChecker(1)
	svc := NewEmployeeService(repo, deptRepo)

	emp, err := svc.Create(CreateEmployeeInput{
		DepartmentID: 1,
		FullName:     "Ivan Ivanov",
		Position:     "Engineer",
	})

	require.NoError(t, err)
	assert.Nil(t, emp.HiredAt)
}
