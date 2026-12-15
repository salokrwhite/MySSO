package org

import (
	"fmt"
	"runtime"
	"strings"
	"sync"

	"mysso/backend/internal/security"
	"mysso/backend/internal/service/rbac"
)

const (
	maxBatchInviteEmails   = 500
	maxBatchManagedMembers = 200
)

type BatchOperationSuccess struct {
	Email string `json:"email"`
	ID    string `json:"id"`
}

type BatchOperationFailure struct {
	Row    int    `json:"row,omitempty"`
	Email  string `json:"email"`
	Reason string `json:"reason"`
}

type BatchOperationResult struct {
	Succeeded []BatchOperationSuccess `json:"succeeded"`
	Failed    []BatchOperationFailure `json:"failed"`
}

type BatchManagedMemberInput struct {
	Email         string   `json:"email"`
	DisplayName   string   `json:"display_name"`
	Password      string   `json:"password"`
	EmployeeNo    string   `json:"employee_no"`
	Title         string   `json:"title"`
	RoleID        string   `json:"role_id"`
	DepartmentIDs []string `json:"department_ids"`
}

func (s *Service) BatchInviteMembers(orgID, inviterUserID string, emails []string, roleID, departmentID string) (BatchOperationResult, error) {
	return s.BatchInviteMembersForActor(rbac.SystemActor(), orgID, inviterUserID, emails, roleID, departmentID)
}

func (s *Service) BatchInviteMembersForActor(actor rbac.ActorContext, orgID, inviterUserID string, emails []string, roleID, departmentID string) (BatchOperationResult, error) {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return BatchOperationResult{}, err
	}
	cleaned := make([]string, 0, len(emails))
	seen := make(map[string]struct{}, len(emails))
	for _, raw := range emails {
		e := strings.ToLower(strings.TrimSpace(raw))
		if e == "" {
			continue
		}
		if _, dup := seen[e]; dup {
			continue
		}
		seen[e] = struct{}{}
		cleaned = append(cleaned, e)
	}
	if len(cleaned) == 0 {
		return BatchOperationResult{}, fmt.Errorf("at least one email is required")
	}
	if len(cleaned) > maxBatchInviteEmails {
		return BatchOperationResult{}, fmt.Errorf("at most %d emails per batch", maxBatchInviteEmails)
	}

	res := BatchOperationResult{
		Succeeded: make([]BatchOperationSuccess, 0),
		Failed:    make([]BatchOperationFailure, 0),
	}
	for idx, email := range cleaned {
		inv, err := s.InviteMemberForActor(actor, orgID, inviterUserID, email, roleID, departmentID)
		if err != nil {
			res.Failed = append(res.Failed, BatchOperationFailure{
				Row:    idx + 1,
				Email:  email,
				Reason: err.Error(),
			})
			continue
		}
		res.Succeeded = append(res.Succeeded, BatchOperationSuccess{
			Email: inv.Email,
			ID:    inv.ID,
		})
	}
	return res, nil
}

func (s *Service) BatchCreateManagedMembers(orgID string, items []BatchManagedMemberInput, defaultRoleID string, defaultDepartmentIDs []string) (BatchOperationResult, error) {
	return s.BatchCreateManagedMembersForActor(rbac.SystemActor(), orgID, items, defaultRoleID, defaultDepartmentIDs)
}

func (s *Service) BatchCreateManagedMembersForActor(actor rbac.ActorContext, orgID string, items []BatchManagedMemberInput, defaultRoleID string, defaultDepartmentIDs []string) (BatchOperationResult, error) {
	if err := s.ensureNotScheduledForDeletion(orgID); err != nil {
		return BatchOperationResult{}, err
	}
	if len(items) == 0 {
		return BatchOperationResult{}, fmt.Errorf("at least one member record is required")
	}
	if len(items) > maxBatchManagedMembers {
		return BatchOperationResult{}, fmt.Errorf("at most %d managed accounts per batch", maxBatchManagedMembers)
	}
	if _, err := s.store.GetOrganization(orgID); err != nil {
		return BatchOperationResult{}, err
	}

	// Pre-hash valid passwords concurrently across a bounded worker pool so 200 bcrypt hashes don't block sequentially.
	preHashed := make([]string, len(items))
	hashErrs := make([]error, len(items))
	workers := runtime.GOMAXPROCS(0)
	if workers < 2 {
		workers = 2
	}
	if workers > 8 {
		workers = 8
	}
	if workers > len(items) {
		workers = len(items)
	}
	jobs := make(chan int, len(items))
	for i := range items {
		email := strings.ToLower(strings.TrimSpace(items[i].Email))
		if email != "" && strings.Contains(email, "@") && len(items[i].Password) >= 8 {
			jobs <- i
		}
	}
	close(jobs)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				preHashed[idx], hashErrs[idx] = security.HashPassword(items[idx].Password)
			}
		}()
	}
	wg.Wait()

	res := BatchOperationResult{
		Succeeded: make([]BatchOperationSuccess, 0),
		Failed:    make([]BatchOperationFailure, 0),
	}
	for idx, item := range items {
		email := strings.ToLower(strings.TrimSpace(item.Email))
		if hashErrs[idx] != nil {
			res.Failed = append(res.Failed, BatchOperationFailure{
				Row:    idx + 1,
				Email:  email,
				Reason: hashErrs[idx].Error(),
			})
			continue
		}
		roleID := strings.TrimSpace(item.RoleID)
		if roleID == "" {
			roleID = strings.TrimSpace(defaultRoleID)
		}
		deptIDs := item.DepartmentIDs
		if len(deptIDs) == 0 && len(defaultDepartmentIDs) > 0 {
			deptIDs = defaultDepartmentIDs
		}
		member, err := s.createManagedMemberWithPasswordHash(
			actor,
			orgID,
			email,
			item.DisplayName,
			item.Password,
			preHashed[idx],
			item.EmployeeNo,
			item.Title,
			roleID,
			deptIDs,
		)
		if err != nil {
			res.Failed = append(res.Failed, BatchOperationFailure{
				Row:    idx + 1,
				Email:  email,
				Reason: err.Error(),
			})
			continue
		}
		res.Succeeded = append(res.Succeeded, BatchOperationSuccess{
			Email: member.Email,
			ID:    member.UserID,
		})
	}
	return res, nil
}
