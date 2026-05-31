package service

import (
	"errors"
	"slices"
	"strings"

	"organizational-structure/internal/core/domain"

	"gorm.io/gorm"
)

type DepartmentRepository interface {
	Create(dept *domain.Department) error
	FindByID(id int) (*domain.Department, error)
	Update(dept *domain.Department) error
	FindChildrenByParentID(parentID int) ([]domain.Department, error)
	FindEmployeesByDepartmentID(deptID int) ([]domain.Employee, error)
	ExistsWithNameAndParent(name string, parentID *int, excludeID *int) (bool, error)
	IsDescendant(ancestorID, descendantID int) (bool, error)
	DeleteCascade(id int) error
	ReassignEmployeesInDepartments(deptIDs []int, toDeptID int) error
	GetAllDescendantIDs(id int) ([]int, error)
}

type DepartmentService struct {
	repo DepartmentRepository
}

func NewDepartmentService(repo DepartmentRepository) *DepartmentService {
	return &DepartmentService{repo: repo}
}

type CreateDepartmentInput struct {
	Name     string
	ParentID *int
}

func (s *DepartmentService) Create(input CreateDepartmentInput) (*domain.Department, error) {
	name := strings.TrimSpace(input.Name)
	if err := validateName(name); err != nil {
		return nil, err
	}

	if input.ParentID != nil {
		if _, err := s.repo.FindByID(*input.ParentID); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, domain.ErrParentNotFound
			}
			return nil, err
		}
	}

	exists, err := s.repo.ExistsWithNameAndParent(name, input.ParentID, nil)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrDuplicateName
	}

	dept := &domain.Department{
		Name:     name,
		ParentID: input.ParentID,
	}
	if err = s.repo.Create(dept); err != nil {
		return nil, err
	}

	return dept, nil
}

type DepartmentTree struct {
	Department *domain.Department
	Employees  []domain.Employee
	Children   []DepartmentTree
}

type GetDepartmentInput struct {
	ID               int
	Depth            int
	IncludeEmployees bool
}

func (s *DepartmentService) Get(input GetDepartmentInput) (*DepartmentTree, error) {
	if input.Depth < 1 || input.Depth > 5 {
		return nil, domain.ErrInvalidDepth
	}

	dept, err := s.repo.FindByID(input.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrDepartmentNotFound
		}
		return nil, err
	}

	tree, err := s.buildTree(dept, input.Depth, input.IncludeEmployees)
	if err != nil {
		return nil, err
	}

	return tree, nil
}

func (s *DepartmentService) buildTree(dept *domain.Department, depth int, includeEmployees bool) (*DepartmentTree, error) {
	tree := &DepartmentTree{Department: dept}

	if includeEmployees {
		employees, err := s.repo.FindEmployeesByDepartmentID(dept.ID)
		if err != nil {
			return nil, err
		}
		tree.Employees = employees
	}

	if depth > 0 {
		children, err := s.repo.FindChildrenByParentID(dept.ID)
		if err != nil {
			return nil, err
		}

		for i := range children {
			var childTree *DepartmentTree
			childTree, err = s.buildTree(&children[i], depth-1, includeEmployees)
			if err != nil {
				return nil, err
			}
			tree.Children = append(tree.Children, *childTree)
		}
	}

	return tree, nil
}

type UpdateDepartmentInput struct {
	ID        int
	Name      *string
	ParentID  *int
	SetParent bool
}

func (s *DepartmentService) Update(input UpdateDepartmentInput) (*domain.Department, error) {
	dept, err := s.repo.FindByID(input.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrDepartmentNotFound
		}
		return nil, err
	}

	newName := dept.Name
	if input.Name != nil {
		newName = strings.TrimSpace(*input.Name)
		if err = validateName(newName); err != nil {
			return nil, err
		}
	}

	newParentID := dept.ParentID
	if input.SetParent {
		newParentID = input.ParentID

		if newParentID != nil {
			if *newParentID == dept.ID {
				return nil, domain.ErrSelfParent
			}

			if _, err = s.repo.FindByID(*newParentID); err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, domain.ErrParentNotFound
				}
				return nil, err
			}

			var isDescendant bool
			isDescendant, err = s.repo.IsDescendant(dept.ID, *newParentID)
			if err != nil {
				return nil, err
			}
			if isDescendant {
				return nil, domain.ErrCycleDetected
			}
		}
	}

	if input.Name != nil || input.SetParent {
		var exists bool
		exists, err = s.repo.ExistsWithNameAndParent(newName, newParentID, &dept.ID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, domain.ErrDuplicateName
		}
	}

	dept.Name = newName
	dept.ParentID = newParentID

	if err = s.repo.Update(dept); err != nil {
		return nil, err
	}

	return dept, nil
}

const (
	DeleteModeCascade  = "cascade"
	DeleteModeReassign = "reassign"
)

type DeleteDepartmentInput struct {
	ID                     int
	Mode                   string
	ReassignToDepartmentID *int
}

func (s *DepartmentService) Delete(input DeleteDepartmentInput) error {
	if _, err := s.repo.FindByID(input.ID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrDepartmentNotFound
		}
		return err
	}

	switch input.Mode {
	case DeleteModeCascade:
		return s.repo.DeleteCascade(input.ID)
	case DeleteModeReassign:
		if input.ReassignToDepartmentID == nil {
			return domain.ErrReassignTargetRequired
		}
		if _, err := s.repo.FindByID(*input.ReassignToDepartmentID); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrReassignTargetNotFound
			}
			return err
		}

		descendantIDs, err := s.repo.GetAllDescendantIDs(input.ID)
		if err != nil {
			return err
		}
		affectedIDs := append([]int{input.ID}, descendantIDs...)

		if slices.Contains(affectedIDs, *input.ReassignToDepartmentID) {
			return domain.ErrReassignTargetInSubtree
		}

		if err = s.repo.ReassignEmployeesInDepartments(affectedIDs, *input.ReassignToDepartmentID); err != nil {
			return err
		}
		return s.repo.DeleteCascade(input.ID)
	default:
		return domain.ErrInvalidDeleteMode
	}
}

func validateName(name string) error {
	if len(name) < 1 || len(name) > 200 {
		return domain.ErrInvalidName
	}
	return nil
}
