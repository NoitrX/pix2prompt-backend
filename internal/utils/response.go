package utils

import "github.com/gin-gonic/gin"

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func RespondError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{
		"error": ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}

func RespondData(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{
		"data": data,
	})
}

func RespondList(c *gin.Context, status int, data any, meta any) {
	c.JSON(status, gin.H{
		"data": data,
		"meta": meta,
	})
}
