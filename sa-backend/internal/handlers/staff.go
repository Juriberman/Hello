package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/models"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type StaffHandler struct {
	queryOptionBuilder *QueryOptionBuilder
	staffService       services.StaffService
}

func NewStaffHandler(staffService services.StaffService, queryOptionBuilder *QueryOptionBuilder) *StaffHandler {
	return &StaffHandler{
		queryOptionBuilder: queryOptionBuilder,
		staffService:       staffService,
	}
}

func (h *StaffHandler) Create(ctx *gin.Context) {
	var req struct {
		Code     string  `json:"code" binding:"required"`
		Name     string  `json:"name" binding:"required"`
		Phone    string  `json:"phone"`
		Email    string  `json:"email"`
		Position string  `json:"position"`
		Salary   float64 `json:"salary"`
		StatusID uint    `json:"status_id"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	m := &models.Staff{
		Code:     req.Code,
		Name:     req.Name,
		Phone:    req.Phone,
		Email:    req.Email,
		Position: req.Position,
		Salary:   req.Salary,
		StatusID: req.StatusID,
	}
	out, err := h.staffService.Create(m)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create staff", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "staff created successfully", out)
}

func (h *StaffHandler) Get(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}

	item, err := h.staffService.Get(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get staff", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "staff retrieved successfully", item)
}

func (h *StaffHandler) List(ctx *gin.Context) {
	opt, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid query option", err.Error())
		return
	}
	rows, total, err := h.staffService.GetAll(opt)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to list staffs", err.Error())
		return
	}
	utils.PaginationResponse(ctx, rows, opt.Pagination.Page, opt.Pagination.PageSize, total)
}

func (h *StaffHandler) Update(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}

	var values map[string]any
	if err := ctx.ShouldBindJSON(&values); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	// optional: validate salary if present
	if raw, exists := values["salary"]; exists {
		f, ok := raw.(float64) // JSON number จะกลายเป็น float64 ใน interface{}
		if !ok {
			utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid salary", "salary must be a number")
			return
		}
		if f < 0 {
			utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid salary", "salary must be >= 0")
			return
		}
	}

	out, err := h.staffService.Update(id, values)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update staff", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "staff updated successfully", out)
}

func (h *StaffHandler) Delete(ctx *gin.Context) {
	id, ok := h.idFromParam(ctx)
	if !ok {
		return
	}

	if err := h.staffService.Delete(id); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete staff", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "staff deleted successfully", nil)
}

func (h *StaffHandler) DeleteMany(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	if err := h.staffService.DeleteMany(req.IDs); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete staffs", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "staffs deleted successfully", nil)
}

func (h *StaffHandler) idFromParam(ctx *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return 0, false
	}
	return uint(id), true
}
