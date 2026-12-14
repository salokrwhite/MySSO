package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
)

func (s *Server) handleOrgListMembers(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	page, pageSize := parsePageParams(c, 20)
	items, total, err := s.services.Org.ListMembers(
		orgItem.ID,
		page,
		pageSize,
		c.Query("keyword"),
		c.Query("status"),
		c.Query("department_id"),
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
	var req struct {
		Email        string `json:"email"`
		RoleID       string `json:"role_id"`
		DepartmentID string `json:"department_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	inv, err := s.services.Org.InviteMember(orgItem.ID, user.ID, req.Email, req.RoleID, req.DepartmentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.invitation.create", "invitation", inv.ID, map[string]any{"email": inv.Email})
	c.JSON(http.StatusCreated, gin.H{"invitation": inv})
}

func (s *Server) handleOrgListInvitations(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	page, pageSize := parsePageParams(c, 20)
	items, total, err := s.services.Org.ListInvitationsByOrgPaged(orgItem.ID, page, pageSize)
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
	if err := s.services.Org.RevokeInvitation(orgItem.ID, invID); err != nil {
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
	if err := s.services.Org.DeleteInvitation(orgItem.ID, invID); err != nil {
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
	deleted, err := s.services.Org.BatchDeleteInvitations(orgItem.ID, req.IDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.invitation.batch_delete", "invitation", "", map[string]any{"count": deleted})
	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}

func (s *Server) handleOrgCreateManagedMember(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	var req struct {
		Email         string   `json:"email"`
		DisplayName   string   `json:"display_name"`
		Password      string   `json:"password"`
		EmployeeNo    string   `json:"employee_no"`
		Title         string   `json:"title"`
		RoleID        string   `json:"role_id"`
		DepartmentIDs []string `json:"department_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	member, err := s.services.Org.CreateManagedMember(orgItem.ID, req.Email, req.DisplayName, req.Password, req.EmployeeNo, req.Title, req.RoleID, req.DepartmentIDs)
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
	updated, err := s.services.Org.UpdateMember(orgItem.ID, targetUserID, req.Status, req.EmployeeNo, req.Title, req.DepartmentIDs, req.RoleIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.member.update", "member", targetUserID, map[string]any{
		"email":  updated.Email,
		"status": string(updated.Status),
	})
	c.JSON(http.StatusOK, gin.H{"member": updated})
}

func (s *Server) handleOrgResetManagedMemberPassword(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	user := c.MustGet("user").(domain.User)
	targetUserID := c.Param("userId")
	var req struct {
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Org.ResetManagedMemberPassword(orgItem.ID, targetUserID, req.Password); err != nil {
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
	if err := s.services.Org.RemoveMember(orgItem.ID, targetUserID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.member.remove", "member", targetUserID, nil)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) handleOrgListDepartments(c *gin.Context) {
	orgItem := c.MustGet("org").(domain.Organization)
	items, err := s.services.Org.ListDepartments(orgItem.ID)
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
	dept, err := s.services.Org.CreateDepartment(orgItem.ID, req.ParentID, req.Name, req.SortOrder)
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
	dept, err := s.services.Org.UpdateDepartment(orgItem.ID, c.Param("deptId"), req.ParentID, req.Name, req.SortOrder)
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
	if err := s.services.Org.DeleteDepartment(orgItem.ID, deptID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.services.Org.RecordOrgAuditLog(orgItem.ID, user.ID, "org.department.delete", "department", deptID, nil)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
