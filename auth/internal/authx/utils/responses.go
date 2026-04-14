package utils

import (
	"time"

	"github.com/gin-gonic/gin"
)

type ErrorDetail struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Status    int           `json:"status"`
	Success   bool          `json:"success"`
	Message   string        `json:"message"`
	Errors    []ErrorDetail `json:"errors,omitempty"`
	TraceID   string        `json:"trace_id,omitempty"`
	Timestamp string        `json:"timestamp"`
}

type SuccessResponse struct {
	Status    int         `json:"status"`
	Success   bool        `json:"success"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	TraceID   string      `json:"trace_id,omitempty"`
	Timestamp string      `json:"timestamp"`
}

func nowRFC3339() string { return time.Now().Format(time.RFC3339) }

func TraceID(c *gin.Context) string {
	if v, ok := c.Get("trace_id"); ok {
		if s, _ := v.(string); s != "" {
			return s
		}
	}
	return ""
}

func RespondOK(c *gin.Context, message string, data interface{}) {
	c.JSON(200, SuccessResponse{
		Status:    200,
		Success:   true,
		Message:   message,
		Data:      data,
		TraceID:   TraceID(c),
		Timestamp: nowRFC3339(),
	})
}

func RespondCreated(c *gin.Context, message string, data interface{}) {
	c.JSON(201, SuccessResponse{
		Status:    201,
		Success:   true,
		Message:   message,
		Data:      data,
		TraceID:   TraceID(c),
		Timestamp: nowRFC3339(),
	})
}

func RespondError(c *gin.Context, status int, message string, details ...ErrorDetail) {
	c.JSON(status, ErrorResponse{
		Status:    status,
		Success:   false,
		Message:   message,
		Errors:    details,
		TraceID:   TraceID(c),
		Timestamp: nowRFC3339(),
	})
}
