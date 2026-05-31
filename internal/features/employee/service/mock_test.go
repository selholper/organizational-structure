package service

import (
	"organizational-structure/internal/core/domain"

	"gorm.io/gorm"
)

type mockEmployeeRepo struct {
	employees map[int]*domain.Employee
	nextID    int
	createErr error
}

func newMockEmployeeRepo() *mockEmployeeRepo {
	return &mockEmployeeRepo{
		employees: make(map[int]*domain.Employee),
		nextID:    1,
	}
}

func (m *mockEmployeeRepo) Create(emp *domain.Employee) error {
	if m.createErr != nil {
		return m.createErr
	}
	emp.ID = m.nextID
	m.nextID++
	m.employees[emp.ID] = emp
	return nil
}

type mockDepartmentChecker struct {
	departments map[int]*domain.Department
}

func newMockDepartmentChecker(ids ...int) *mockDepartmentChecker {
	m := &mockDepartmentChecker{departments: make(map[int]*domain.Department)}
	for _, id := range ids {
		m.departments[id] = &domain.Department{ID: id}
	}
	return m
}

func (m *mockDepartmentChecker) FindByID(id int) (*domain.Department, error) {
	dept, ok := m.departments[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return dept, nil
}
