package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"mysso/backend/internal/domain"
)

func (s *Server) handleAdminDeleteAllLogs(c *gin.Context, fn func(adminID string) (int64, error)) {
	admin := c.MustGet("user").(domain.User)
	deleted, err := fn(admin.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": deleted})
}

func (s *Server) handleAdminBatchDeleteLogs(c *gin.Context, fn func(adminID string, ids []string) error) {
	admin := c.MustGet("user").(domain.User)
	var req batchLogIDsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := fn(admin.ID, req.LogIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func writePagedJSON(c *gin.Context, items any, total, page, pageSize int) {
	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func paginateSlice[T any](allItems []T, page, pageSize int) ([]T, int) {
	total := len(allItems)
	start := (page - 1) * pageSize
	if start < 0 || start >= total {
		return []T{}, total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return allItems[start:end], total
}
