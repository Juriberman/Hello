package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type StaffStatusHandler struct {
	queryOptionBuilder *QueryOptionBuilder
	staffStatusService services.StaffStatusService
}

func NewStaffStatusHandler(staffStatusService services.StaffStatusService, queryOptionBuilder *QueryOptionBuilder) *StaffStatusHandler {
	return &StaffStatusHandler{
		queryOptionBuilder: queryOptionBuilder,
		staffStatusService: staffStatusService,
	}
}

func (h *StaffStatusHandler) Create(ctx *gin.Context) {
	var req struct {
		Status string `json:"status"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	m := &models.StaffStatus{
		Status: req.Status,
	}
	out, err := h.staffStatusService.Create(m)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create staff_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "staff_status created successfully", out)
}

func (h *StaffStatusHandler) Get(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}
	item, err := h.staffStatusService.Get(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get staff_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "staff_status retrieved successfully", item)
}

func (h *StaffStatusHandler) List(ctx *gin.Context) {
	opt, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid query option", err.Error())
		return
	}
	rows, total, err := h.staffStatusService.GetAll(opt)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to list staff_statuses", err.Error())
		return
	}
	utils.PaginationResponse(ctx, rows, opt.Pagination.Page, opt.Pagination.PageSize, total)
}

func (h *StaffStatusHandler) Update(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}
	var values map[string]any
	if err := ctx.ShouldBindJSON(&values); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	out, err := h.staffStatusService.Update(id, values)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update staff_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "staff_status updated successfully", out)
}

func (h *StaffStatusHandler) Delete(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}
	if err := h.staffStatusService.Delete(id); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete staff_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "staff_status deleted successfully", nil)
}

func (h *StaffStatusHandler) DeleteMany(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	if err := h.staffStatusService.DeleteMany(req.IDs); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete staff_statuses", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "staff_statuses deleted successfully", nil)
}

func (h *StaffStatusHandler) idFromParam(ctx *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return 0, false
	}
	return uint(id), true
}
