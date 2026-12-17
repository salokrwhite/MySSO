package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func (s *Server) handleDeleteAllAuditLogs(c *gin.Context) {
	s.handleAdminDeleteAllLogs(c, s.services.Admin.DeleteAllAuditLogs)
}

func (s *Server) handleDeleteAllOrgAccessLogs(c *gin.Context) {
	s.handleAdminDeleteAllLogs(c, s.services.Admin.DeleteAllOrgAccessLogs)
}

func (s *Server) handleDeleteAllEmailSendLogs(c *gin.Context) {
	s.handleAdminDeleteAllLogs(c, s.services.Admin.DeleteAllEmailSendLogs)
}

func (s *Server) handleDeleteAllPhoneSendLogs(c *gin.Context) {
	s.handleAdminDeleteAllLogs(c, s.services.Admin.DeleteAllPhoneSendLogs)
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
	writePagedJSON(c, items, total, page, pageSize)
}

func (s *Server) handleBatchDeleteUserOperationLogs(c *gin.Context) {
	s.handleAdminBatchDeleteLogs(c, s.services.Admin.DeleteUserOperationLogsByIDs)
}

func (s *Server) handleDeleteAllUserOperationLogs(c *gin.Context) {
	s.handleAdminDeleteAllLogs(c, s.services.Admin.DeleteAllUserOperationLogs)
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
	writePagedJSON(c, items, total, page, pageSize)
}

func (s *Server) handleBatchDeleteLoginHistory(c *gin.Context) {
	s.handleAdminBatchDeleteLogs(c, s.services.Admin.DeleteLoginHistoryByIDs)
}

func (s *Server) handleDeleteAllLoginHistory(c *gin.Context) {
	s.handleAdminDeleteAllLogs(c, s.services.Admin.DeleteAllLoginHistory)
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
	writePagedJSON(c, items, total, page, pageSize)
}

func (s *Server) handleBatchDeleteNotificationLogs(c *gin.Context) {
	s.handleAdminBatchDeleteLogs(c, s.services.Admin.HardDeleteUserNotificationsByIDs)
}

func (s *Server) handleDeleteAllNotificationLogs(c *gin.Context) {
	s.handleAdminDeleteAllLogs(c, s.services.Admin.HardDeleteAllUserNotifications)
}
