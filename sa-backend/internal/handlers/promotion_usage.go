package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
	"gorm.io/gorm"
)

type PromotionUsageHandler struct {
	service *services.PromotionUsageService
}

func NewPromotionUsageHandler(s *services.PromotionUsageService) *PromotionUsageHandler {
	return &PromotionUsageHandler{service: s}
}

// ใช้โปรโมชันกับ booking
// POST /bookings/:booking_id/promotions/:code/use
func (h *PromotionUsageHandler) Use(ctx *gin.Context) {
	bid64, err := strconv.ParseUint(ctx.Param("booking_id"), 10, 64)
	if err != nil || bid64 == 0 {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid booking id", "booking_id must be positive integer")
		return
	}
	code := ctx.Param("code")
	if code == "" {
		code = ctx.Param("promotion_id")
	}
	if code == "" {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid promotion code", "code required")
		return
	}

	res, err := h.service.UsePromotion(services.UsePromotionInput{
		BookingID:     uint(bid64),
		PromotionCode: code,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to use promotion", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "promotion applied", res)
}

// ยกเลิกโปรโมชันออกจาก booking
// DELETE /bookings/:booking_id/promotions/use
func (h *PromotionUsageHandler) Remove(ctx *gin.Context) {
	bid64, err := strconv.ParseUint(ctx.Param("booking_id"), 10, 64)
	if err != nil || bid64 == 0 {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid booking id", "booking_id must be positive integer")
		return
	}
	booking, err := h.service.RemovePromotionFromBooking(uint(bid64))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "promotion usage not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to remove promotion", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "promotion removed", booking)
}

// List promotion usages แบบเบา ๆ
// GET /promotion-usages
func (h *PromotionUsageHandler) List(ctx *gin.Context) {
	page := 1
	pageSize := 10
	if v := ctx.Query("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			page = n
		}
	}
	if v := ctx.Query("page_size"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 200 {
			pageSize = n
		}
	}
	items, total, err := h.service.List(page, pageSize)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to list promotion usages", err.Error())
		return
	}
	utils.PaginationResponse(ctx, items, page, pageSize, total)
}
