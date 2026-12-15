package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) handleAdminHardDeleteDeveloperAccessLogs(c *gin.Context) {
	var req batchDeveloperAccessLogsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.services.AccessControl.HardDeleteDeveloperAccessLogs(req.LogIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (s *Server) handleAdminDeveloperAccessLogs(c *gin.Context) {
	page, pageSize := parsePageParams(c, 20)
	result, err := s.services.AccessControl.ListAllDeveloperAccessLogsPaginated(page, pageSize)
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
