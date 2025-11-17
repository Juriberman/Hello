package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type FeedbackTypeHandler struct {
	queryOptionBuilder *QueryOptionBuilder
	typeService        *services.FeedbackTypeService
}

func NewFeedbackTypeHandler(typeService *services.FeedbackTypeService, queryOptionBuilder *QueryOptionBuilder) *FeedbackTypeHandler {
	return &FeedbackTypeHandler{
		queryOptionBuilder: queryOptionBuilder,
		typeService:        typeService,
	}
}

func (h *FeedbackTypeHandler) CreateType(ctx *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	row, err := h.typeService.CreateType(services.CreateFeedbackTypeParam{
		Name: req.Name,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create feedback_type", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "feedback_type created successfully", row)
}

func (h *FeedbackTypeHandler) GetType(ctx *gin.Context) {
	id, ok := h.getIDFromParam(ctx)
	if !ok {
		return
	}
	row, err := h.typeService.GetType(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get feedback_type", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "feedback_type retrieved successfully", row)
}

func (h *FeedbackTypeHandler) GetTypes(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to build query options", err.Error())
		return
	}
	rows, total, err := h.typeService.GetTypes(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to get feedback_types", err.Error())
		return
	}
	utils.PaginationResponse(ctx, rows, option.Pagination.Page, option.Pagination.PageSize, total)
}

func (h *FeedbackTypeHandler) UpdateType(ctx *gin.Context) {
	id, ok := h.getIDFromParam(ctx)
	if !ok {
		return
	}
	var req struct {
		Name *string `json:"name"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	row, err := h.typeService.UpdateType(id, services.UpdateFeedbackTypeParam{
		Name: req.Name,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update feedback_type", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "feedback_type updated successfully", row)
}

func (h *FeedbackTypeHandler) DeleteType(ctx *gin.Context) {
	id, ok := h.getIDFromParam(ctx)
	if !ok {
		return
	}
	if err := h.typeService.DeleteType(id); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete feedback_type", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "feedback_type deleted successfully", nil)
}

func (h *FeedbackTypeHandler) DeleteTypes(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	if err := h.typeService.DeleteTypes(req.IDs); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete feedback_types", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "feedback_types deleted successfully", nil)
}

func (h *FeedbackTypeHandler) getIDFromParam(ctx *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return 0, false
	}
	return uint(id), true
}

func (h *FeedbackTypeHandler) Create(ctx *gin.Context) {
	h.CreateType(ctx)
}

func (h *FeedbackTypeHandler) List(ctx *gin.Context) {
	h.GetTypes(ctx)
}

func (h *FeedbackTypeHandler) Get(ctx *gin.Context) {
	h.GetType(ctx)
}

func (h *FeedbackTypeHandler) Update(ctx *gin.Context) {
	h.UpdateType(ctx)
}

func (h *FeedbackTypeHandler) DeleteMany(ctx *gin.Context) {
	h.DeleteTypes(ctx)
}

func (h *FeedbackTypeHandler) Delete(ctx *gin.Context) {
	h.DeleteType(ctx)
}
