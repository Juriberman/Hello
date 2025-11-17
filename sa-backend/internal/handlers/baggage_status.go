package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type BaggageStatusHandler struct {
	queryOptionBuilder   *QueryOptionBuilder
	baggageStatusService services.BaggageStatusService
}

func NewBaggageStatusHandler(s services.BaggageStatusService, qob *QueryOptionBuilder) *BaggageStatusHandler {
	return &BaggageStatusHandler{
		queryOptionBuilder:   qob,
		baggageStatusService: s,
	}
}

func (h *BaggageStatusHandler) Create(ctx *gin.Context) {
	var req struct {
		BaggageStatusId string `json:"baggage_status_id" binding:"required"`
		Status          string `json:"status"            binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	m := &models.BaggageStatus{
		BaggageStatusId: req.BaggageStatusId,
		Status:          req.Status,
	}
	out, err := h.baggageStatusService.Create(m)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create baggage_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "baggage_status created successfully", out)
}

func (h *BaggageStatusHandler) Get(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}
	item, err := h.baggageStatusService.Get(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get baggage_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "baggage_status retrieved successfully", item)
}

func (h *BaggageStatusHandler) List(ctx *gin.Context) {
	opt, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid query option", err.Error())
		return
	}
	rows, total, err := h.baggageStatusService.GetAll(opt)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to list baggage_statuses", err.Error())
		return
	}
	utils.PaginationResponse(ctx, rows, opt.Pagination.Page, opt.Pagination.PageSize, total)
}

func (h *BaggageStatusHandler) Update(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}
	var values map[string]any
	if err := ctx.ShouldBindJSON(&values); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	out, err := h.baggageStatusService.Update(id, values)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update baggage_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "baggage_status updated successfully", out)
}

func (h *BaggageStatusHandler) Delete(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}
	if err := h.baggageStatusService.Delete(id); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete baggage_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "baggage_status deleted successfully", nil)
}

func (h *BaggageStatusHandler) DeleteMany(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	if err := h.baggageStatusService.DeleteMany(req.IDs); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete baggage_statuses", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "baggage_statuses deleted successfully", nil)
}

func (h *BaggageStatusHandler) idFromParam(ctx *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return 0, false
	}
	return uint(id), true
}
