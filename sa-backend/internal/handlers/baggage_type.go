package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type BaggageTypeHandler struct {
	queryOptionBuilder *QueryOptionBuilder
	baggageTypeService services.BaggageTypeService
}

func NewBaggageTypeHandler(s services.BaggageTypeService, qob *QueryOptionBuilder) *BaggageTypeHandler {
	return &BaggageTypeHandler{
		queryOptionBuilder: qob,
		baggageTypeService: s,
	}
}

func (h *BaggageTypeHandler) Create(ctx *gin.Context) {
	var req struct {
		BaggageTypeId string `json:"baggage_type_id" binding:"required"`
		Type          string `json:"type"            binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	m := &models.BaggageType{
		BaggageTypeId: req.BaggageTypeId,
		Type:          req.Type,
	}
	out, err := h.baggageTypeService.Create(m)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create baggage_type", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "baggage_type created successfully", out)
}

func (h *BaggageTypeHandler) Get(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}
	item, err := h.baggageTypeService.Get(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get baggage_type", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "baggage_type retrieved successfully", item)
}

func (h *BaggageTypeHandler) List(ctx *gin.Context) {
	opt, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid query option", err.Error())
		return
	}
	rows, total, err := h.baggageTypeService.GetAll(opt)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to list baggage_types", err.Error())
		return
	}
	utils.PaginationResponse(ctx, rows, opt.Pagination.Page, opt.Pagination.PageSize, total)
}

func (h *BaggageTypeHandler) Update(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}
	var values map[string]any
	if err := ctx.ShouldBindJSON(&values); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	out, err := h.baggageTypeService.Update(id, values)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update baggage_type", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "baggage_type updated successfully", out)
}

func (h *BaggageTypeHandler) Delete(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}
	if err := h.baggageTypeService.Delete(id); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete baggage_type", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "baggage_type deleted successfully", nil)
}

func (h *BaggageTypeHandler) DeleteMany(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	if err := h.baggageTypeService.DeleteMany(req.IDs); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete baggage_types", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "baggage_types deleted successfully", nil)
}

func (h *BaggageTypeHandler) idFromParam(ctx *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return 0, false
	}
	return uint(id), true
}
