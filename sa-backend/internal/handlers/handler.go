package handlers

import "github.com/gin-gonic/gin"

type CRUDHandler interface {
	Create(ctx *gin.Context)
	List(ctx *gin.Context)
	Get(ctx *gin.Context)
	Update(ctx *gin.Context)
	DeleteMany(ctx *gin.Context)
	Delete(ctx *gin.Context)
}
