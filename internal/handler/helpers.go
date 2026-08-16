package handler

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"reading-notes-api/internal/service"
)

func parseID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: id must be a positive integer", service.ErrInvalidInput)
	}
	return id, nil
}

func parsePagination(c *gin.Context) (int, int, error) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		return 0, 0, fmt.Errorf("%w: page must be an integer", service.ErrInvalidInput)
	}
	pageSize, err := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if err != nil {
		return 0, 0, fmt.Errorf("%w: page_size must be an integer", service.ErrInvalidInput)
	}
	return page, pageSize, nil
}

func parseOptionalInt64(value string) (int64, error) {
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: must be an integer", service.ErrInvalidInput)
	}
	return parsed, nil
}

func parseOptionalBool(value string) (*bool, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return nil, fmt.Errorf("%w: must be a boolean", service.ErrInvalidInput)
	}
	return &parsed, nil
}
