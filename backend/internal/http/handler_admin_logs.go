package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/domain"
)

func (s *Server) handleDeleteAllAuditLogs(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	deleted, err := s.services.Admin.DeleteAllAuditLogs(admin.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}

func (s *Server) handleDeleteAllDeveloperAccessLogs(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	deleted, err := s.services.Admin.DeleteAllDeveloperAccessLogs(admin.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}

func (s *Server) handleDeleteAllEmailSendLogs(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	deleted, err := s.services.Admin.DeleteAllEmailSendLogs(admin.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}

func (s *Server) handleDeleteAllPhoneSendLogs(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	deleted, err := s.services.Admin.DeleteAllPhoneSendLogs(admin.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}

func (s *Server) handleAdminListUserOperationLogs(c *gin.Context) {
	page, pageSize := parsePageParams(c, 20)
	keyword := strings.TrimSpace(c.Query("keyword"))
	action := strings.TrimSpace(c.Query("action"))
	items, total, err := s.services.Admin.ListAllUserOperationLogsPaginated(page, pageSize, keyword, action)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

func (s *Server) handleBatchDeleteUserOperationLogs(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req batchAuditLogsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Admin.DeleteUserOperationLogsByIDs(admin.ID, req.LogIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (s *Server) handleDeleteAllUserOperationLogs(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	deleted, err := s.services.Admin.DeleteAllUserOperationLogs(admin.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}

func (s *Server) handleAdminListLoginHistory(c *gin.Context) {
	page, pageSize := parsePageParams(c, 20)
	keyword := strings.TrimSpace(c.Query("keyword"))
	result := strings.TrimSpace(c.Query("result"))
	items, total, err := s.services.Admin.ListAllLoginHistoryPaginated(page, pageSize, keyword, result)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

func (s *Server) handleBatchDeleteLoginHistory(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req batchAuditLogsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Admin.DeleteLoginHistoryByIDs(admin.ID, req.LogIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (s *Server) handleDeleteAllLoginHistory(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	deleted, err := s.services.Admin.DeleteAllLoginHistory(admin.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}

func (s *Server) handleAdminListNotificationLogs(c *gin.Context) {
	page, pageSize := parsePageParams(c, 20)
	keyword := strings.TrimSpace(c.Query("keyword"))
	notifType := strings.TrimSpace(c.Query("type"))
	status := strings.TrimSpace(c.Query("status"))
	items, total, err := s.services.Admin.ListAllUserNotificationsPaginated(page, pageSize, keyword, notifType, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

func (s *Server) handleBatchDeleteNotificationLogs(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	var req batchAuditLogsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.Admin.HardDeleteUserNotificationsByIDs(admin.ID, req.LogIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (s *Server) handleDeleteAllNotificationLogs(c *gin.Context) {
	admin := c.MustGet("user").(domain.User)
	deleted, err := s.services.Admin.HardDeleteAllUserNotifications(admin.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}
