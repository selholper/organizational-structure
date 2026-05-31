package dto

import (
	"time"

	"organizational-structure/internal/core/domain"
	"organizational-structure/internal/features/department/service"
)

type CreateDepartmentRequest struct {
	Name     string `json:"name"`
	ParentID *int   `json:"parent_id"`
}

type UpdateDepartmentRequest struct {
	Name     *string `json:"name"`
	ParentID *int    `json:"parent_id"`
}

type DepartmentResponse struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	ParentID  *int      `json:"parent_id"`
	CreatedAt time.Time `json:"created_at"`
}

func NewDepartmentResponse(d *domain.Department) DepartmentResponse {
	return DepartmentResponse{
		ID:        d.ID,
		Name:      d.Name,
		ParentID:  d.ParentID,
		CreatedAt: d.CreatedAt,
	}
}

type EmployeeResponse struct {
	ID           int        `json:"id"`
	DepartmentID int        `json:"department_id"`
	FullName     string     `json:"full_name"`
	Position     string     `json:"position"`
	HiredAt      *time.Time `json:"hired_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

func NewEmployeeResponse(e *domain.Employee) EmployeeResponse {
	return EmployeeResponse{
		ID:           e.ID,
		DepartmentID: e.DepartmentID,
		FullName:     e.FullName,
		Position:     e.Position,
		HiredAt:      e.HiredAt,
		CreatedAt:    e.CreatedAt,
	}
}

type DepartmentTreeResponse struct {
	Department DepartmentResponse       `json:"department"`
	Employees  []EmployeeResponse       `json:"employees,omitempty"`
	Children   []DepartmentTreeResponse `json:"children"`
}

func NewDepartmentTreeResponse(tree *service.DepartmentTree, includeEmployees bool) DepartmentTreeResponse {
	resp := DepartmentTreeResponse{
		Department: NewDepartmentResponse(tree.Department),
		Children:   make([]DepartmentTreeResponse, 0, len(tree.Children)),
	}

	if includeEmployees {
		resp.Employees = make([]EmployeeResponse, 0, len(tree.Employees))
		for i := range tree.Employees {
			resp.Employees = append(resp.Employees, NewEmployeeResponse(&tree.Employees[i]))
		}
	}

	for i := range tree.Children {
		resp.Children = append(resp.Children, NewDepartmentTreeResponse(&tree.Children[i], includeEmployees))
	}

	return resp
}
