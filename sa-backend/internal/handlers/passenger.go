package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type PassengerHandler struct {
	queryOptionBuilder *QueryOptionBuilder
	passengerService   *services.PassengerService
}

func NewPassengerHandler(passengerService *services.PassengerService, queryOptionBuilder *QueryOptionBuilder) *PassengerHandler {
	return &PassengerHandler{
		queryOptionBuilder: queryOptionBuilder,
		passengerService:   passengerService,
	}
}

func (h *PassengerHandler) CreatePassenger(ctx *gin.Context) {
	var req struct {
		Name      string `json:"name" binding:"required"`
		Phone     string `json:"phone" binding:"required"`
		CitizenID string `json:"citizen_id" binding:"required"`
		StatusID  uint   `json:"status_id" binding:"required"`
		UserID    uint   `json:"user_id"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	passenger, err := h.passengerService.CreatePassenger(services.CreatePassengerParam{
		Name:      req.Name,
		Phone:     req.Phone,
		CitizenID: req.CitizenID,
		StatusID:  req.StatusID,
		UserID:    req.UserID,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create passenger", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusCreated, "passenger created sucessfully", passenger)
}

func (h *PassengerHandler) GetPassenger(ctx *gin.Context) {
	id, ok := h.getPassengerIDFromParam(ctx)
	if !ok {
		return
	}

	passenger, err := h.passengerService.GetPassenger(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get passenger", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "passenger retrieved sucessfully", passenger)
}

func (h *PassengerHandler) GetPassengers(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to get permissions", err.Error())
		return
	}

	permissions, total, err := h.passengerService.GetPassengers(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to get permissions", err.Error())
		return
	}

	utils.PaginationResponse(ctx, permissions, option.Pagination.Page, option.Pagination.PageSize, total)
}

func (h *PassengerHandler) UpdatePassenger(ctx *gin.Context) {
	id, ok := h.getPassengerIDFromParam(ctx)
	if !ok {
		return
	}

	var req struct {
		Name      string `json:"name"`
		Phone     string `json:"phone"`
		CitizenID string `json:"citizen_id"`
		StatusID  uint   `json:"status_id"`
		UserID    uint   `json:"user_id"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	passenger, err := h.passengerService.UpdatePassenger(id, services.UpdatePassengerParam{
		Name:      req.Name,
		Phone:     req.Phone,
		CitizenID: req.CitizenID,
		StatusID:  req.StatusID,
		UserID:    req.UserID,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get passenger", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "passenger updated sucessfully", passenger)
}

func (h *PassengerHandler) DeletePassenger(ctx *gin.Context) {
	id, ok := h.getPassengerIDFromParam(ctx)
	if !ok {
		return
	}

	if err := h.passengerService.DeletePassenger(id); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete passenger", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "passenger deleted sucessfully", nil)
}

func (h *PassengerHandler) DeletePassengers(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	if err := h.passengerService.DeletePassengers(req.IDs); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete passenger", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "passenger deleted sucessfully", nil)
}

func (h *PassengerHandler) getPassengerIDFromParam(ctx *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return 0, false
	}
	return uint(id), true
}

// implement CRUDHandler

func (h *PassengerHandler) Create(ctx *gin.Context) {
	h.CreatePassenger(ctx)
}

func (h *PassengerHandler) List(ctx *gin.Context) {
	h.GetPassengers(ctx)
}

func (h *PassengerHandler) Get(ctx *gin.Context) {
	h.GetPassenger(ctx)
}

func (h *PassengerHandler) Update(ctx *gin.Context) {
	h.UpdatePassenger(ctx)
}

func (h *PassengerHandler) DeleteMany(ctx *gin.Context) {
	h.DeletePassengers(ctx)
}

func (h *PassengerHandler) Delete(ctx *gin.Context) {
	h.DeletePassenger(ctx)
}
