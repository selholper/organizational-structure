package repository

import (
	"organizational-structure/internal/core/domain"

	"gorm.io/gorm"
)

type DepartmentRepository struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) *DepartmentRepository {
	return &DepartmentRepository{db: db}
}

func (r *DepartmentRepository) Create(dept *domain.Department) error {
	return r.db.Create(dept).Error
}

func (r *DepartmentRepository) FindByID(id int) (*domain.Department, error) {
	var dept domain.Department
	err := r.db.First(&dept, id).Error
	if err != nil {
		return nil, err
	}
	return &dept, nil
}

func (r *DepartmentRepository) Update(dept *domain.Department) error {
	return r.db.Save(dept).Error
}

func (r *DepartmentRepository) FindChildrenByParentID(parentID int) ([]domain.Department, error) {
	var children []domain.Department
	err := r.db.Where("parent_id = ?", parentID).Order("created_at ASC").Find(&children).Error
	return children, err
}

func (r *DepartmentRepository) FindEmployeesByDepartmentID(deptID int) ([]domain.Employee, error) {
	var employees []domain.Employee
	err := r.db.Where("department_id = ?", deptID).Order("created_at ASC").Find(&employees).Error
	return employees, err
}

func (r *DepartmentRepository) ExistsWithNameAndParent(name string, parentID *int, excludeID *int) (bool, error) {
	query := r.db.Model(&domain.Department{}).Where("name = ?", name)

	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}

	if excludeID != nil {
		query = query.Where("id != ?", *excludeID)
	}

	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

func (r *DepartmentRepository) IsDescendant(ancestorID, descendantID int) (bool, error) {
	var dept domain.Department
	err := r.db.First(&dept, descendantID).Error
	if err != nil {
		return false, err
	}

	currentID := descendantID
	for {
		var current domain.Department
		err := r.db.First(&current, currentID).Error
		if err != nil {
			return false, err
		}

		if current.ParentID == nil {
			return false, nil
		}

		if *current.ParentID == ancestorID {
			return true, nil
		}

		currentID = *current.ParentID
	}
}

func (r *DepartmentRepository) DeleteCascade(id int) error {
	return r.db.Delete(&domain.Department{}, id).Error
}

func (r *DepartmentRepository) ReassignEmployeesInDepartments(deptIDs []int, toDeptID int) error {
	if len(deptIDs) == 0 {
		return nil
	}
	return r.db.Model(&domain.Employee{}).
		Where("department_id IN ?", deptIDs).
		Update("department_id", toDeptID).Error
}

func (r *DepartmentRepository) GetAllDescendantIDs(id int) ([]int, error) {
	var ids []int
	if err := r.collectDescendantIDs(id, &ids); err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *DepartmentRepository) collectDescendantIDs(parentID int, ids *[]int) error {
	var childIDs []int
	if err := r.db.Model(&domain.Department{}).Where("parent_id = ?", parentID).Pluck("id", &childIDs).Error; err != nil {
		return err
	}

	for _, childID := range childIDs {
		*ids = append(*ids, childID)
		if err := r.collectDescendantIDs(childID, ids); err != nil {
			return err
		}
	}

	return nil
}
