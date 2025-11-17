package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type BookingSeatHandler struct {
	queryOptionBuilder  *QueryOptionBuilder
	bookingSeatsService *services.BookingSeatService
}

func NewBookingSeatHandler(bookingSeatsService *services.BookingSeatService, queryOptionBuilder *QueryOptionBuilder) *BookingSeatHandler {
	return &BookingSeatHandler{
		queryOptionBuilder:  queryOptionBuilder,
		bookingSeatsService: bookingSeatsService,
	}
}

func (h *BookingSeatHandler) CreateBookingSeat(ctx *gin.Context) {
	var req struct {
		BookingID   uint `json:"booking_id"   binding:"required"`
		PassengerID uint `json:"passenger_id" binding:"required"`
		SeatID      uint `json:"seat_id"      binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	row, err := h.bookingSeatsService.CreateBookingSeat(services.CreateBookingSeatParam{
		BookingID:   req.BookingID,
		PassengerID: req.PassengerID,
		SeatID:      req.SeatID,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create booking seat", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "booking seat created successfully", row)
}

func (h *BookingSeatHandler) GetBookingSeat(ctx *gin.Context) {
	id, ok := h.getIDFromParam(ctx)
	if !ok {
		return
	}
	row, err := h.bookingSeatsService.GetBookingSeat(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get booking seat", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "booking seat retrieved successfully", row)
}

func (h *BookingSeatHandler) GetBookingSeats(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to build query options", err.Error())
		return
	}
	rows, total, err := h.bookingSeatsService.GetBookingSeats(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to get booking seats", err.Error())
		return
	}
	utils.PaginationResponse(ctx, rows, option.Pagination.Page, option.Pagination.PageSize, total)
}

func (h *BookingSeatHandler) UpdateBookingSeat(ctx *gin.Context) {
	id, ok := h.getIDFromParam(ctx)
	if !ok {
		return
	}
	var req struct {
		BookingID   *uint `json:"booking_id"`
		PassengerID *uint `json:"passenger_id"`
		SeatID      *uint `json:"seat_id"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	row, err := h.bookingSeatsService.UpdateBookingSeat(id, services.UpdateBookingSeatParam{
		BookingID:   req.BookingID,
		PassengerID: req.PassengerID,
		SeatID:      req.SeatID,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update booking seat", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "booking seat updated successfully", row)
}

func (h *BookingSeatHandler) DeleteBookingSeat(ctx *gin.Context) {
	id, ok := h.getIDFromParam(ctx)
	if !ok {
		return
	}
	if err := h.bookingSeatsService.DeleteBookingSeat(id); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete booking seat", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "booking seat deleted successfully", nil)
}

func (h *BookingSeatHandler) DeleteBookingSeats(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	if err := h.bookingSeatsService.DeleteBookingSeats(req.IDs); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete booking seats", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "booking seats deleted successfully", nil)
}

func (h *BookingSeatHandler) getIDFromParam(ctx *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return 0, false
	}
	return uint(id), true
}

func (h *BookingSeatHandler) Create(ctx *gin.Context) {
	h.CreateBookingSeat(ctx)
}
func (h *BookingSeatHandler) List(ctx *gin.Context) {
	h.GetBookingSeats(ctx)
}
func (h *BookingSeatHandler) Get(ctx *gin.Context) {
	h.GetBookingSeat(ctx)
}
func (h *BookingSeatHandler) Update(ctx *gin.Context) {
	h.UpdateBookingSeat(ctx)
}
func (h *BookingSeatHandler) DeleteMany(ctx *gin.Context) {
	h.DeleteBookingSeats(ctx)
}
func (h *BookingSeatHandler) Delete(ctx *gin.Context) {
	h.DeleteBookingSeat(ctx)
}
