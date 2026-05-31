package service

import (
	"organizational-structure/internal/core/domain"

	"gorm.io/gorm"
)

type mockDepartmentRepo struct {
	departments map[int]*domain.Department
	nextID      int
	existsName  bool
	isDescend   bool
}

func newMockRepo() *mockDepartmentRepo {
	return &mockDepartmentRepo{
		departments: make(map[int]*domain.Department),
		nextID:      1,
	}
}

func (m *mockDepartmentRepo) Create(dept *domain.Department) error {
	dept.ID = m.nextID
	m.nextID++
	m.departments[dept.ID] = dept
	return nil
}

func (m *mockDepartmentRepo) FindByID(id int) (*domain.Department, error) {
	dept, ok := m.departments[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return dept, nil
}

func (m *mockDepartmentRepo) Update(dept *domain.Department) error {
	m.departments[dept.ID] = dept
	return nil
}

func (m *mockDepartmentRepo) FindChildrenByParentID(parentID int) ([]domain.Department, error) {
	var children []domain.Department
	for _, d := range m.departments {
		if d.ParentID != nil && *d.ParentID == parentID {
			children = append(children, *d)
		}
	}
	return children, nil
}

func (m *mockDepartmentRepo) FindEmployeesByDepartmentID(deptID int) ([]domain.Employee, error) {
	return nil, nil
}

func (m *mockDepartmentRepo) ExistsWithNameAndParent(name string, parentID *int, excludeID *int) (bool, error) {
	return m.existsName, nil
}

func (m *mockDepartmentRepo) IsDescendant(ancestorID, descendantID int) (bool, error) {
	return m.isDescend, nil
}

func (m *mockDepartmentRepo) DeleteCascade(id int) error {
	delete(m.departments, id)
	return nil
}

func (m *mockDepartmentRepo) ReassignEmployeesInDepartments(deptIDs []int, toDeptID int) error {
	return nil
}

func (m *mockDepartmentRepo) GetAllDescendantIDs(id int) ([]int, error) {
	return nil, nil
}
