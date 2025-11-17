package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type BookingHandler struct {
	queryOptionBuilder *QueryOptionBuilder
	bookingService     *services.BookingService
}

func NewBookingHandler(bookingService *services.BookingService, queryOptionBuilder *QueryOptionBuilder) *BookingHandler {
	return &BookingHandler{
		queryOptionBuilder: queryOptionBuilder,
		bookingService:     bookingService,
	}
}

func (h *BookingHandler) CreateBooking(ctx *gin.Context) {
	var req struct {
		TripID        uint    `json:"trip_id"`
		Status        string  `json:"status" binding:"required"`
		Subtotal      float64 `json:"subtotal" binding:"required"`
		DiscountTotal float64 `json:"discount_total"`
		FinalTotal    float64 `json:"final_total" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	booking, err := h.bookingService.CreateBooking(services.CreateBookingParam{
		TripID:        req.TripID,
		Status:        req.Status,
		Subtotal:      req.Subtotal,
		DiscountTotal: req.DiscountTotal,
		FinalTotal:    req.FinalTotal,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create booking", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusCreated, "booking created successfully", booking)
}

func (h *BookingHandler) GetBooking(ctx *gin.Context) {
	id, ok := h.getBookingIDFromParam(ctx)
	if !ok {
		return
	}

	booking, err := h.bookingService.GetBooking(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get booking", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "booking retrieved successfully", booking)
}

func (h *BookingHandler) GetBookingSummary(ctx *gin.Context) {
	id, ok := h.getBookingIDFromParam(ctx)
	if !ok {
		return
	}

	summary, err := h.bookingService.GetGetBookingSummary(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get booking", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "booking retrieved successfully", summary)
}

func (h *BookingHandler) GetBookings(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to build query options", err.Error())
		return
	}

	bookings, total, err := h.bookingService.GetBookings(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to get bookings", err.Error())
		return
	}

	utils.PaginationResponse(ctx, bookings, option.Pagination.Page, option.Pagination.PageSize, total)
}

func (h *BookingHandler) UpdateBooking(ctx *gin.Context) {
	id, ok := h.getBookingIDFromParam(ctx)
	if !ok {
		return
	}

	var req struct {
		TripID        *uint    `json:"trip_id"`
		Status        *string  `json:"status"`
		Subtotal      *float64 `json:"subtotal"`
		DiscountTotal *float64 `json:"discount_total"`
		FinalTotal    *float64 `json:"final_total"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	booking, err := h.bookingService.UpdateBooking(id, services.UpdateBookingParam{
		TripID:        req.TripID,
		Status:        req.Status,
		Subtotal:      req.Subtotal,
		DiscountTotal: req.DiscountTotal,
		FinalTotal:    req.FinalTotal,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update booking", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "booking updated successfully", booking)
}

func (h *BookingHandler) DeleteBooking(ctx *gin.Context) {
	id, ok := h.getBookingIDFromParam(ctx)
	if !ok {
		return
	}

	if err := h.bookingService.DeleteBooking(id); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete booking", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "booking deleted successfully", nil)
}

func (h *BookingHandler) DeleteBookings(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	if err := h.bookingService.DeleteBookings(req.IDs); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete bookings", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "bookings deleted successfully", nil)
}

func (h *BookingHandler) getBookingIDFromParam(ctx *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return 0, false
	}
	return uint(id), true
}

func (h *BookingHandler) Create(ctx *gin.Context) {
	h.CreateBooking(ctx)
}
func (h *BookingHandler) List(ctx *gin.Context) {
	h.GetBookings(ctx)
}
func (h *BookingHandler) Get(ctx *gin.Context) {
	h.GetBooking(ctx)
}
func (h *BookingHandler) Update(ctx *gin.Context) {
	h.UpdateBooking(ctx)
}
func (h *BookingHandler) DeleteMany(ctx *gin.Context) {
	h.DeleteBookings(ctx)
}
func (h *BookingHandler) Delete(ctx *gin.Context) {
	h.DeleteBooking(ctx)
}

func (h *BookingHandler) DraftBooking(ctx *gin.Context) {
	var req services.CreateAsyncBookingRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	// inject user id
	if userID, ok := ctx.Get("user_id"); ok {
		id := userID.(uint)
		req.UserID = &id
	}

	booking, err := h.bookingService.DraftBooking(ctx.Request.Context(), req)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create booking", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusCreated, "booking created successfully", booking)
}

func (h *BookingHandler) FinalizeBooking(ctx *gin.Context) {
	id, ok := h.getBookingIDFromParam(ctx)
	if !ok {
		return
	}

	var req struct {
		PromotionCode *string `json:"promotion_code"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	booking, err := h.bookingService.FinalizeBooking(ctx.Request.Context(), services.FinalizeBookingRequest{
		BookingID:     id,
		PromotionCode: req.PromotionCode,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create booking", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusCreated, "booking created successfully", booking)
}

func (h *BookingHandler) ApplyPromotion(ctx *gin.Context) {
	bookingIDStr := ctx.Param("id")
	bookingID, err := strconv.Atoi(bookingIDStr)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}

	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	updated, promo, err := h.bookingService.ApplyPromotionCode(ctx.Request.Context(), uint(bookingID), req.Code)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to apply promotion", err.Error())
		return
	}

	resp := struct {
		Subtotal      float64           `json:"subtotal"`
		DiscountTotal float64           `json:"discount_total"`
		FinalTotal    float64           `json:"final_total"`
		Promotion     *models.Promotion `json:"promotion,omitempty"`
	}{
		Subtotal:      updated.Subtotal,
		DiscountTotal: updated.DiscountTotal,
		FinalTotal:    updated.FinalTotal,
		Promotion:     promo,
	}

	utils.SuccessResponse(ctx, http.StatusOK, "promotion applied", resp)
}
