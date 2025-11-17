package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type BaggageHandler struct {
	queryOptionBuilder *QueryOptionBuilder
	baggageService     services.BaggageService
}

func NewBaggageHandler(s services.BaggageService, qob *QueryOptionBuilder) *BaggageHandler {
	return &BaggageHandler{
		queryOptionBuilder: qob,
		baggageService:     s,
	}
}

func (h *BaggageHandler) Create(ctx *gin.Context) {
	var req struct {
		BaggageId       string  `json:"baggage_id"        binding:"required"`
		Weight          float64 `json:"weight"            binding:"required"`
		PassengerID     uint    `json:"passenger_id"      binding:"required"`
		TripID          *uint   `json:"trip_id"` // optional
		BaggageTypeID   uint    `json:"baggage_type_id"   binding:"required"`
		BaggageStatusID uint    `json:"baggage_status_id" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	m := &models.Baggage{
		BaggageId:       req.BaggageId,
		Weight:          req.Weight,
		PassengerID:     req.PassengerID,
		TripID:          req.TripID,
		BaggageTypeID:   req.BaggageTypeID,
		BaggageStatusID: req.BaggageStatusID,
	}
	out, err := h.baggageService.Create(m)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create baggage", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "baggage created successfully", out)
}

func (h *BaggageHandler) Get(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}
	item, err := h.baggageService.Get(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get baggage", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "baggage retrieved successfully", item)
}

func (h *BaggageHandler) List(ctx *gin.Context) {
	opt, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid query option", err.Error())
		return
	}
	rows, total, err := h.baggageService.GetAll(opt)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to list baggage", err.Error())
		return
	}
	utils.PaginationResponse(ctx, rows, opt.Pagination.Page, opt.Pagination.PageSize, total)
}

func (h *BaggageHandler) Update(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}
	var values map[string]any
	if err := ctx.ShouldBindJSON(&values); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	out, err := h.baggageService.Update(id, values)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update baggage", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "baggage updated successfully", out)
}

func (h *BaggageHandler) Delete(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}
	if err := h.baggageService.Delete(id); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete baggage", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "baggage deleted successfully", nil)
}

func (h *BaggageHandler) DeleteMany(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	if err := h.baggageService.DeleteMany(req.IDs); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete baggage", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "baggage deleted successfully", nil)
}

func (h *BaggageHandler) idFromParam(ctx *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return 0, false
	}
	return uint(id), true
}
