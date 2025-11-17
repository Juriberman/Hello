package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
	"gorm.io/gorm"
)

type PromotionHandler struct {
	service            *services.PromotionService
	queryOptionBuilder *QueryOptionBuilder
}

func NewPromotionHandler(s *services.PromotionService, qb *QueryOptionBuilder) *PromotionHandler {
	return &PromotionHandler{service: s, queryOptionBuilder: qb}
}

// POST /
func (h *PromotionHandler) CreatePromotion(ctx *gin.Context) {
	var req services.CreatePromotionInput
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.CreatePromotion(req)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to create promotion", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "promotion created successfully", item)
}

// GET /
func (h *PromotionHandler) GetPromotions(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get promotions", err.Error())
		return
	}

	items, total, err := h.service.GetPromotions(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get promotions", err.Error())
		return
	}

	utils.PaginationResponse(ctx, items, option.Pagination.Page, option.Pagination.PageSize, total)
}

// GET /:id
func (h *PromotionHandler) GetPromotion(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	item, err := h.service.GetPromotion(uint(id64))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "promotion not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get promotion", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "promotion retrieved successfully", item)
}

// PATCH /:id
func (h *PromotionHandler) UpdatePromotion(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	var req services.UpdatePromotionInput
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.UpdatePromotion(uint(id64), req)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "promotion not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to update promotion", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "promotion updated successfully", item)
}

// DELETE /:id
func (h *PromotionHandler) DeletePromotion(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	if err := h.service.DeletePromotion(uint(id64)); err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "promotion not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete promotion", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "promotion deleted successfully", gin.H{"id": id64})
}

type deletePromotionsRequest struct {
	IDs []uint `json:"ids" binding:"required"`
}

// DELETE /
func (h *PromotionHandler) DeletePromotions(ctx *gin.Context) {
	var req deletePromotionsRequest
	if err := ctx.ShouldBindJSON(&req); err != nil || len(req.IDs) == 0 {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", "ids required")
		return
	}
	n, err := h.service.DeletePromotions(req.IDs)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete promotions", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "promotions deleted successfully", gin.H{"deleted": n})

}

func (h *PromotionHandler) Create(ctx *gin.Context)     { h.CreatePromotion(ctx) }
func (h *PromotionHandler) List(ctx *gin.Context)       { h.GetPromotions(ctx) }
func (h *PromotionHandler) Get(ctx *gin.Context)        { h.GetPromotion(ctx) }
func (h *PromotionHandler) Update(ctx *gin.Context)     { h.UpdatePromotion(ctx) }
func (h *PromotionHandler) DeleteMany(ctx *gin.Context) { h.DeletePromotions(ctx) }
func (h *PromotionHandler) Delete(ctx *gin.Context)     { h.DeletePromotion(ctx) }
