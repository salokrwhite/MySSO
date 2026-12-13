package org

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
)

func (s *Service) ListDepartments(orgID string) ([]domain.OrgDepartment, error) {
	return s.store.ListOrgDepartments(orgID)
}

func (s *Service) CreateDepartment(orgID, parentID, name string, sortOrder int) (domain.OrgDepartment, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.OrgDepartment{}, fmt.Errorf("department name is required")
	}
	parentID = strings.TrimSpace(parentID)
	deptID := "dept_" + uuid.NewString()
	path := "/" + deptID
	if parentID != "" {
		parent, err := s.store.GetOrgDepartment(parentID)
		if err != nil || parent.OrgID != orgID {
			return domain.OrgDepartment{}, fmt.Errorf("parent department not found")
		}
		path = parent.Path + "/" + deptID
	}
	now := time.Now().UTC()
	dept := domain.OrgDepartment{
		ID:        deptID,
		OrgID:     orgID,
		ParentID:  parentID,
		Path:      path,
		Name:      name,
		SortOrder: sortOrder,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateOrgDepartment(dept); err != nil {
		return domain.OrgDepartment{}, err
	}
	return dept, nil
}

func (s *Service) UpdateDepartment(orgID, deptID, parentID, name string, sortOrder int) (domain.OrgDepartment, error) {
	existing, err := s.store.GetOrgDepartment(deptID)
	if err != nil || existing.OrgID != orgID {
		return domain.OrgDepartment{}, fmt.Errorf("department not found")
	}
	if trimmed := strings.TrimSpace(name); trimmed != "" {
		existing.Name = trimmed
	}
	existing.SortOrder = sortOrder
	parentID = strings.TrimSpace(parentID)
	oldPath := existing.Path
	newPath := "/" + existing.ID
	if parentID != "" {
		if parentID == existing.ID {
			return domain.OrgDepartment{}, fmt.Errorf("department cannot be its own parent")
		}
		parent, pErr := s.store.GetOrgDepartment(parentID)
		if pErr != nil || parent.OrgID != orgID {
			return domain.OrgDepartment{}, fmt.Errorf("parent department not found")
		}
		if parent.Path == oldPath || strings.HasPrefix(parent.Path, oldPath+"/") {
			return domain.OrgDepartment{}, fmt.Errorf("cannot move department into its own descendant")
		}
		newPath = parent.Path + "/" + existing.ID
	}
	existing.ParentID = parentID
	existing.Path = newPath
	existing.UpdatedAt = time.Now().UTC()
	if err := s.store.UpdateOrgDepartment(existing); err != nil {
		return domain.OrgDepartment{}, err
	}
	if oldPath != newPath {
		if err := s.store.UpdateOrgDepartmentPaths(orgID, oldPath, newPath); err != nil {
			return domain.OrgDepartment{}, err
		}
	}
	return existing, nil
}

func (s *Service) DeleteDepartment(orgID, deptID string) error {
	all, err := s.store.ListOrgDepartments(orgID)
	if err != nil {
		return err
	}
	for _, d := range all {
		if d.ParentID == deptID {
			return fmt.Errorf("cannot delete department that still has child departments")
		}
	}
	return s.store.DeleteOrgDepartment(orgID, deptID)
}
