package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
	"gorm.io/gorm"
)

type PassengerStatusHandler struct {
	service            *services.PassengerStatusService
	queryOptionBuilder *QueryOptionBuilder
}

func NewPassengerStatusHandler(s *services.PassengerStatusService, qb *QueryOptionBuilder) *PassengerStatusHandler {
	return &PassengerStatusHandler{service: s, queryOptionBuilder: qb}
}

// CREATE
func (h *PassengerStatusHandler) CreatePassengerStatus(ctx *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.CreatePassengerStatus(services.CreatePassengerStatusParam{Name: req.Name})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create passenger_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "passenger_status created successfully", item)
}

// GET (list)
func (h *PassengerStatusHandler) GetPassengerStatuses(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get passenger_statuses", err.Error())
		return
	}
	items, total, err := h.service.GetPassengerStatuses(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get passenger_statuses", err.Error())
		return
	}
	utils.PaginationResponse(ctx, items, option.Pagination.Page, option.Pagination.PageSize, total)
}

// GET /:id (single)
func (h *PassengerStatusHandler) GetPassengerStatus(ctx *gin.Context) {
	id, ok := h.getPassengerIDFromParam(ctx)
	if !ok {
		return
	}
	item, err := h.service.GetPassengerStatus(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "passenger_status not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get passenger_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "passenger_status retrieved successfully", item)
}

// UPDATE /:id
func (h *PassengerStatusHandler) UpdatePassengerStatus(ctx *gin.Context) {
	id, ok := h.getPassengerIDFromParam(ctx)
	if !ok {
		return
	}
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.UpdatePassengerStatus(id, services.UpdatePassengerStatusParam{Name: req.Name})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "passenger_status not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update passenger_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "passenger_status updated successfully", item)
}

// DELETE /:id (single)
func (h *PassengerStatusHandler) DeletePassengerStatus(ctx *gin.Context) {
	id, ok := h.getPassengerIDFromParam(ctx)
	if !ok {
		return
	}
	if err := h.service.DeletePassengerStatus(id); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete passenger_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "passenger_status deleted successfully", nil)
}

// DELETE "" (bulk by ids)
func (h *PassengerStatusHandler) DeletePassengerStatuses(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required,min=1"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	affected, err := h.service.DeletePassengerStatuses(req.IDs)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete passenger_statuses", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "passenger_statuses deleted successfully", gin.H{"deleted": affected})
}

func (h *PassengerStatusHandler) getPassengerIDFromParam(ctx *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return 0, false
	}
	return uint(id), true
}

// implement CRUDHandler

func (h *PassengerStatusHandler) Create(ctx *gin.Context) {
	h.CreatePassengerStatus(ctx)
}

func (h *PassengerStatusHandler) List(ctx *gin.Context) {
	h.GetPassengerStatuses(ctx)
}

func (h *PassengerStatusHandler) Get(ctx *gin.Context) {
	h.GetPassengerStatus(ctx)
}

func (h *PassengerStatusHandler) Update(ctx *gin.Context) {
	h.UpdatePassengerStatus(ctx)
}

func (h *PassengerStatusHandler) DeleteMany(ctx *gin.Context) {
	h.DeletePassengerStatuses(ctx)
}

func (h *PassengerStatusHandler) Delete(ctx *gin.Context) {
	h.DeletePassengerStatus(ctx)
}
