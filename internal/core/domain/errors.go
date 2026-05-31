package domain

import "errors"

var (
	ErrDepartmentNotFound      = errors.New("department not found")
	ErrEmployeeNotFound        = errors.New("employee not found")
	ErrDuplicateName           = errors.New("department name must be unique within the same parent")
	ErrSelfParent              = errors.New("department cannot be its own parent")
	ErrCycleDetected           = errors.New("moving department would create a cycle in the tree")
	ErrInvalidName             = errors.New("name must be between 1 and 200 characters")
	ErrInvalidFullName         = errors.New("full_name must be between 1 and 200 characters")
	ErrInvalidPosition         = errors.New("position must be between 1 and 200 characters")
	ErrInvalidDepth            = errors.New("depth must be between 1 and 5")
	ErrReassignTargetRequired  = errors.New("reassign_to_department_id is required when mode is reassign")
	ErrReassignTargetNotFound  = errors.New("reassign target department not found")
	ErrReassignTargetInSubtree = errors.New("reassign target cannot be within the deleted subtree")
	ErrInvalidDeleteMode       = errors.New("mode must be either cascade or reassign")
	ErrParentNotFound          = errors.New("parent department not found")
)
