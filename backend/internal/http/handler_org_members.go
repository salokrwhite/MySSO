package http

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
	orgsvc "mysso/backend/internal/service/org"
)

func (s *Server) handleOrgListMembers(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	page, pageSize := parsePageParams(c, 20)
	items, total, err := s.services.Org.ListMembersForActor(
		s.currentOrgActor(c),
		orgItem.ID,
		page,
		pageSize,
		c.Query("keyword"),
		c.Query("status"),
		c.Query("department_id"),
		c.Query("account_type"),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

func (s *Server) handleOrgInviteMember(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	if !s.allowRateLimited(c, "org_invite:"+user.ID+":"+c.ClientIP(), 60, time.Minute) {
		return
	}
	var req struct {
		Email        string `json:"email"`
		RoleID       string `json:"role_id"`
		DepartmentID string `json:"department_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	inv, err := s.services.Org.InviteMemberForActor(s.currentOrgActor(c), orgItem.ID, user.ID, req.Email, req.RoleID, req.DepartmentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.invitation.create", "invitation", inv.ID, map[string]any{"email": inv.Email})
	if s.isNotificationTypeEnabled("org_invitation_received") {
		s.notifyUserByEmail(inv.Email, NotificationEvent{
			Type:    "org_invitation_received",
			OrgID:   orgItem.ID,
			OrgName: orgItem.Name,
		})
	}
	inv.Token = ""
	c.JSON(http.StatusCreated, gin.H{"invitation": inv})
}

func (s *Server) handleOrgBatchInviteMembers(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	if !s.allowRateLimited(c, "org_batch_invite:"+user.ID+":"+c.ClientIP(), 10, time.Minute) {
		return
	}
	var req struct {
		Emails       []string `json:"emails"`
		RoleID       string   `json:"role_id"`
		DepartmentID string   `json:"department_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := s.services.Org.BatchInviteMembersForActor(s.currentOrgActor(c), orgItem.ID, user.ID, req.Emails, req.RoleID, req.DepartmentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.invitation.batch_create", "invitation", orgItem.ID, map[string]any{
		"succeeded": len(res.Succeeded),
		"failed":    len(res.Failed),
	})
	if s.isNotificationTypeEnabled("org_invitation_received") {
		for _, item := range res.Succeeded {
			s.notifyUserByEmail(item.Email, NotificationEvent{
				Type:    "org_invitation_received",
				OrgID:   orgItem.ID,
				OrgName: orgItem.Name,
			})
		}
	}
	c.JSON(http.StatusOK, res)
}

func (s *Server) handleOrgListInvitations(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	page, pageSize := parsePageParams(c, 20)
	items, total, err := s.services.Org.ListInvitationsByOrgPagedForActor(s.currentOrgActor(c), orgItem.ID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (s *Server) handleOrgRevokeInvitation(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	invID := c.Param("invId")
	if err := s.services.Org.RevokeInvitationForActor(s.currentOrgActor(c), orgItem.ID, invID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.invitation.revoke", "invitation", invID, nil)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleOrgDeleteInvitation(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	invID := c.Param("invId")
	if err := s.services.Org.DeleteInvitationForActor(s.currentOrgActor(c), orgItem.ID, invID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.invitation.delete", "invitation", invID, nil)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleOrgBatchDeleteInvitations(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	deleted, err := s.services.Org.BatchDeleteInvitationsForActor(s.currentOrgActor(c), orgItem.ID, req.IDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.invitation.batch_delete", "invitation", "", map[string]any{"count": deleted})
	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}

func (s *Server) handleOrgCheckManagedMemberEmail(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	if !s.allowRateLimited(c, "org_check_email:"+user.ID+":"+c.ClientIP(), 30, time.Minute) {
		return
	}
	email := strings.TrimSpace(c.Query("email"))
	res, err := s.services.Org.CheckManagedMemberEmail(orgItem.ID, email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (s *Server) handleOrgCreateManagedMember(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	var req struct {
		Email               string   `json:"email"`
		DisplayName         string   `json:"display_name"`
		Password            string   `json:"password"`
		EmployeeNo          string   `json:"employee_no"`
		Title               string   `json:"title"`
		RoleID              string   `json:"role_id"`
		DepartmentIDs       []string `json:"department_ids"`
		ForcePasswordChange *bool    `json:"force_password_change"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	forcePasswordChange := true
	if req.ForcePasswordChange != nil {
		forcePasswordChange = *req.ForcePasswordChange
	}
	member, err := s.services.Org.CreateManagedMemberForActor(s.currentOrgActor(c), orgItem.ID, req.Email, req.DisplayName, req.Password, req.EmployeeNo, req.Title, req.RoleID, req.DepartmentIDs, forcePasswordChange)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.member.managed.create", "member", member.UserID, map[string]any{
		"email": member.Email,
		"name":  member.DisplayName,
	})
	c.JSON(http.StatusCreated, gin.H{"member": member})
}

func (s *Server) handleOrgBatchCreateManagedMembers(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	if !s.allowRateLimited(c, "org_batch_managed:"+user.ID+":"+c.ClientIP(), 10, time.Minute) {
		return
	}
	var req struct {
		Items                []orgsvc.BatchManagedMemberInput `json:"items"`
		DefaultRoleID        string                           `json:"default_role_id"`
		DefaultDepartmentIDs []string                         `json:"default_department_ids"`
		ForcePasswordChange  *bool                            `json:"force_password_change"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	forcePasswordChange := true
	if req.ForcePasswordChange != nil {
		forcePasswordChange = *req.ForcePasswordChange
	}
	res, err := s.services.Org.BatchCreateManagedMembersForActor(s.currentOrgActor(c), orgItem.ID, req.Items, req.DefaultRoleID, req.DefaultDepartmentIDs, forcePasswordChange)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.member.managed.batch_create", "member", orgItem.ID, map[string]any{
		"succeeded": len(res.Succeeded),
		"failed":    len(res.Failed),
	})
	c.JSON(http.StatusOK, res)
}

func (s *Server) handleOrgUpdateMember(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	targetUserID := c.Param("userId")
	var req struct {
		Status        domain.OrgMemberStatus `json:"status"`
		EmployeeNo    string                 `json:"employee_no"`
		Title         string                 `json:"title"`
		DepartmentIDs []string               `json:"department_ids"`
		RoleIDs       []string               `json:"role_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	prevMember, prevErr := s.services.Org.GetMember(orgItem.ID, targetUserID)
	updated, err := s.services.Org.UpdateMemberForActor(s.currentOrgActor(c), orgItem.ID, targetUserID, req.Status, req.EmployeeNo, req.Title, req.DepartmentIDs, req.RoleIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	action := "org.member.update"
	if prevErr == nil && prevMember.Status != updated.Status {
		if updated.Status == domain.OrgMemberSuspended {
			action = "org.member.suspend"
		} else if updated.Status == domain.OrgMemberActive {
			action = "org.member.enable"
		}
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, action, "member", targetUserID, map[string]any{
		"email":    updated.Email,
		"status":   string(updated.Status),
		"org_name": orgItem.Name,
	})
	if action == "org.member.suspend" {
		s.emitUserNotification(targetUserID, "org", "org_member_suspended", orgItem.ID, orgItem.Name, "", "", "")
	} else if action == "org.member.enable" {
		s.emitUserNotification(targetUserID, "org", "org_member_enabled", orgItem.ID, orgItem.Name, "", "", "")
	}
	c.JSON(http.StatusOK, gin.H{"member": updated})
}

func (s *Server) handleOrgResetManagedMemberPassword(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	targetUserID := c.Param("userId")
	var req struct {
		Password            string `json:"password"`
		ForcePasswordChange *bool  `json:"force_password_change"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	forcePasswordChange := true
	if req.ForcePasswordChange != nil {
		forcePasswordChange = *req.ForcePasswordChange
	}
	if err := s.services.Org.ResetManagedMemberPasswordForActor(s.currentOrgActor(c), orgItem.ID, targetUserID, req.Password, forcePasswordChange); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.member.reset_password", "member", targetUserID, nil)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleOrgRemoveMember(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	targetUserID := c.Param("userId")
	if err := s.services.Org.RemoveMemberForActor(s.currentOrgActor(c), orgItem.ID, targetUserID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.member.remove", "member", targetUserID, map[string]any{
		"org_name": orgItem.Name,
	})
	s.emitUserNotification(targetUserID, "org", "org_member_removed", orgItem.ID, orgItem.Name, "", "", "")
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleOrgListDepartments(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	items, err := s.services.Org.ListDepartmentsForActor(s.currentOrgActor(c), orgItem.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) handleOrgCreateDepartment(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	var req struct {
		ParentID  string `json:"parent_id"`
		Name      string `json:"name"`
		SortOrder int    `json:"sort_order"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	dept, err := s.services.Org.CreateDepartmentForActor(s.currentOrgActor(c), orgItem.ID, req.ParentID, req.Name, req.SortOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.department.create", "department", dept.ID, map[string]any{"name": dept.Name})
	c.JSON(http.StatusCreated, gin.H{"department": dept})
}

func (s *Server) handleOrgUpdateDepartment(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	var req struct {
		ParentID  string `json:"parent_id"`
		Name      string `json:"name"`
		SortOrder int    `json:"sort_order"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	dept, err := s.services.Org.UpdateDepartmentForActor(s.currentOrgActor(c), orgItem.ID, c.Param("deptId"), req.ParentID, req.Name, req.SortOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.department.update", "department", dept.ID, map[string]any{"name": dept.Name})
	c.JSON(http.StatusOK, gin.H{"department": dept})
}

func (s *Server) handleOrgDeleteDepartment(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	deptID := c.Param("deptId")
	if err := s.services.Org.DeleteDepartmentForActor(s.currentOrgActor(c), orgItem.ID, deptID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.department.delete", "department", deptID, nil)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
