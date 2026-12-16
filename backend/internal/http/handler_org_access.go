package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) handleAdminHardDeleteOrgAccessLogs(c *gin.Context) {
	var req batchOrgAccessLogsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.AccessControl.HardDeleteOrgAccessLogs(req.LogIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (s *Server) handleAdminOrgAccessLogs(c *gin.Context) {
	page, pageSize := parsePageParams(c, 20)
	result, err := s.services.AccessControl.ListAllOrgAccessLogsPaginated(page, pageSize)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     result.Items,
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}
