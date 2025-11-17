package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type SeatHandler struct {
	service            *services.SeatService
	queryOptionBuilder *QueryOptionBuilder
}

func NewSeatHandler(s *services.SeatService, qb *QueryOptionBuilder) *SeatHandler {
	return &SeatHandler{service: s, queryOptionBuilder: qb}
}

// POST /api/seats
func (h *SeatHandler) CreateSeat(ctx *gin.Context) {
	var req struct {
		Name      string `json:"name"       binding:"required"`
		VehicleID uint   `json:"vehicle_id" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.CreateSeat(services.CreateSeatParam{Name: req.Name, VehicleID: req.VehicleID})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to create seat", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "seat created successfully", item)
}

// GET /api/seats  (รองรับ ?vehicle_id=xx)
func (h *SeatHandler) GetSeats(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get seats", err.Error())
		return
	}
	if v := ctx.Query("vehicle_id"); v != "" {
		id64, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid vehicle_id", err.Error())
			return
		}
		items, total, err := h.service.GetSeatsByVehicleID(uint(id64), option)
		if err != nil {
			utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get seats", err.Error())
			return
		}
		utils.PaginationResponse(ctx, items, option.Pagination.Page, option.Pagination.PageSize, total)
		return
	}

	// default: ทั้งหมด
	items, total, err := h.service.GetSeats(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get seats", err.Error())
		return
	}
	utils.PaginationResponse(ctx, items, option.Pagination.Page, option.Pagination.PageSize, total)
}

// GET /api/seats/:id
func (h *SeatHandler) GetSeat(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	item, err := h.service.GetSeat(uint(id64))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "seat not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get seat", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "seat retrieved successfully", item)
}

// PATCH /api/seats/:id
func (h *SeatHandler) UpdateSeat(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	var req struct {
		Name *string `json:"name"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	if req.Name == nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "no fields to update", "provide at least one field")
		return
	}
	item, err := h.service.UpdateSeat(uint(id64), services.UpdateSeatParam{Name: req.Name})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "seat not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update seat", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "seat updated successfully", item)
}

// DELETE /api/seats/:id
func (h *SeatHandler) DeleteSeat(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	if err := h.service.DeleteSeat(uint(id64)); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete seat", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "seat deleted successfully", gin.H{"id": uint(id64)})
}

// DELETE /api/seats (bulk)
func (h *SeatHandler) DeleteSeats(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required,min=1"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	n, err := h.service.DeleteSeats(req.IDs)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete seats", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "seats deleted successfully", gin.H{"deleted": n})
}

// implement CRUDHandler

func (h *SeatHandler) Create(ctx *gin.Context) {
	h.CreateSeat(ctx)
}

func (h *SeatHandler) List(ctx *gin.Context) {
	h.GetSeats(ctx)
}

func (h *SeatHandler) Get(ctx *gin.Context) {
	h.GetSeat(ctx)
}

func (h *SeatHandler) Update(ctx *gin.Context) {
	h.UpdateSeat(ctx)
}

func (h *SeatHandler) DeleteMany(ctx *gin.Context) {
	h.DeleteSeats(ctx)
}

func (h *SeatHandler) Delete(ctx *gin.Context) {
	h.DeleteSeat(ctx)
}
