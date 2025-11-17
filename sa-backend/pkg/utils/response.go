package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SuccessResponse(ctx *gin.Context, statusCode int, message string, data any) {
	ctx.JSON(statusCode, gin.H{
		"success": true,
		"message": message,
		"data":    data,
	})
}

func ErrorResponse(ctx *gin.Context, statusCode int, message string, error any) {
	ctx.JSON(statusCode, gin.H{
		"success": false,
		"message": message,
		"error":   error,
	})
}

func PaginationResponse(ctx *gin.Context, data any, page, limit, total int) {
	response := gin.H{
		"records": data,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"total_page": (total + limit - 1) / limit,
		},
	}
	SuccessResponse(ctx, http.StatusOK, "records retrieved successfully", response)
}
