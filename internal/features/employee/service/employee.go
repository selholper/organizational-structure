package service

import (
	"errors"
	"strings"
	"time"

	"organizational-structure/internal/core/domain"

	"gorm.io/gorm"
)

type EmployeeRepository interface {
	Create(emp *domain.Employee) error
}

type DepartmentChecker interface {
	FindByID(id int) (*domain.Department, error)
}

type EmployeeService struct {
	repo     EmployeeRepository
	deptRepo DepartmentChecker
}

func NewEmployeeService(repo EmployeeRepository, deptRepo DepartmentChecker) *EmployeeService {
	return &EmployeeService{repo: repo, deptRepo: deptRepo}
}

type CreateEmployeeInput struct {
	DepartmentID int
	FullName     string
	Position     string
	HiredAt      *time.Time
}

func (s *EmployeeService) Create(input CreateEmployeeInput) (*domain.Employee, error) {
	fullName := strings.TrimSpace(input.FullName)
	if len(fullName) < 1 || len(fullName) > 200 {
		return nil, domain.ErrInvalidFullName
	}

	position := strings.TrimSpace(input.Position)
	if len(position) < 1 || len(position) > 200 {
		return nil, domain.ErrInvalidPosition
	}

	if _, err := s.deptRepo.FindByID(input.DepartmentID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrDepartmentNotFound
		}
		return nil, err
	}

	emp := &domain.Employee{
		DepartmentID: input.DepartmentID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      input.HiredAt,
	}
	if err := s.repo.Create(emp); err != nil {
		return nil, err
	}

	return emp, nil
}
