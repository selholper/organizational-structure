package service

import (
	"testing"

	"organizational-structure/internal/core/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreate_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewDepartmentService(repo)

	dept, err := svc.Create(CreateDepartmentInput{Name: "  Backend  "})

	require.NoError(t, err)
	assert.Equal(t, "Backend", dept.Name)
	assert.Equal(t, 1, dept.ID)
	assert.Nil(t, dept.ParentID)
}

func TestCreate_EmptyName(t *testing.T) {
	repo := newMockRepo()
	svc := NewDepartmentService(repo)

	_, err := svc.Create(CreateDepartmentInput{Name: "   "})

	assert.ErrorIs(t, err, domain.ErrInvalidName)
}

func TestCreate_DuplicateName(t *testing.T) {
	repo := newMockRepo()
	repo.existsName = true
	svc := NewDepartmentService(repo)

	_, err := svc.Create(CreateDepartmentInput{Name: "Backend"})

	assert.ErrorIs(t, err, domain.ErrDuplicateName)
}

func TestCreate_ParentNotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewDepartmentService(repo)
	missing := 999

	_, err := svc.Create(CreateDepartmentInput{Name: "Backend", ParentID: &missing})

	assert.ErrorIs(t, err, domain.ErrParentNotFound)
}

func TestUpdate_SelfParent(t *testing.T) {
	repo := newMockRepo()
	svc := NewDepartmentService(repo)
	root, _ := svc.Create(CreateDepartmentInput{Name: "Root"})

	_, err := svc.Update(UpdateDepartmentInput{ID: root.ID, SetParent: true, ParentID: &root.ID})

	assert.ErrorIs(t, err, domain.ErrSelfParent)
}

func TestUpdate_CycleDetected(t *testing.T) {
	repo := newMockRepo()
	repo.isDescend = true
	svc := NewDepartmentService(repo)
	root, _ := svc.Create(CreateDepartmentInput{Name: "Root"})
	child, _ := svc.Create(CreateDepartmentInput{Name: "Child"})

	_, err := svc.Update(UpdateDepartmentInput{ID: root.ID, SetParent: true, ParentID: &child.ID})

	assert.ErrorIs(t, err, domain.ErrCycleDetected)
}

func TestGet_InvalidDepth(t *testing.T) {
	repo := newMockRepo()
	svc := NewDepartmentService(repo)

	_, err := svc.Get(GetDepartmentInput{ID: 1, Depth: 6})

	assert.ErrorIs(t, err, domain.ErrInvalidDepth)
}

func TestGet_NotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewDepartmentService(repo)

	_, err := svc.Get(GetDepartmentInput{ID: 1, Depth: 1})

	assert.ErrorIs(t, err, domain.ErrDepartmentNotFound)
}

func TestDelete_ReassignRequiresTarget(t *testing.T) {
	repo := newMockRepo()
	svc := NewDepartmentService(repo)
	root, _ := svc.Create(CreateDepartmentInput{Name: "Root"})

	err := svc.Delete(DeleteDepartmentInput{ID: root.ID, Mode: DeleteModeReassign})

	assert.ErrorIs(t, err, domain.ErrReassignTargetRequired)
}

func TestDelete_InvalidMode(t *testing.T) {
	repo := newMockRepo()
	svc := NewDepartmentService(repo)
	root, _ := svc.Create(CreateDepartmentInput{Name: "Root"})

	err := svc.Delete(DeleteDepartmentInput{ID: root.ID, Mode: "wrong"})

	assert.ErrorIs(t, err, domain.ErrInvalidDeleteMode)
}

func TestDelete_CascadeSuccess(t *testing.T) {
	repo := newMockRepo()
	svc := NewDepartmentService(repo)
	root, _ := svc.Create(CreateDepartmentInput{Name: "Root"})

	err := svc.Delete(DeleteDepartmentInput{ID: root.ID, Mode: DeleteModeCascade})

	require.NoError(t, err)
	_, getErr := svc.Get(GetDepartmentInput{ID: root.ID, Depth: 1})
	assert.ErrorIs(t, getErr, domain.ErrDepartmentNotFound)
}
