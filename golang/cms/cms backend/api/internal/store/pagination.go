package store

import (
	"strconv"
	
	"github.com/gin-gonic/gin"
)

type PaginatedUserQuery struct {
	Limit  int `json:"limit" validate:"gte=1,lte=100"`
	Offset int `json:"offset" validate:"gte=0"`
	Sort   string `json:"sort" validate:"oneof=asc desc"` // optional: can default to desc
}

// ParseFromContext extracts query params from Gin context
func (q *PaginatedUserQuery) ParseFromContext(c *gin.Context) {
	if limitStr := c.DefaultQuery("limit", "10"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			q.Limit = limit
		} else {
			q.Limit = 10
		}
	}

	if offsetStr := c.DefaultQuery("offset", "0"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil {
			q.Offset = offset
		} else {
			q.Offset = 0
		}
	}

	q.Sort = c.DefaultQuery("sort", "desc") // default to descending
}
// parseTime safely parses a datetime string and returns formatted or empty string
