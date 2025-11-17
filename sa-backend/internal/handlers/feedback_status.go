package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
	"gorm.io/gorm"
)

type FeedbackStatusHandler struct {
	service            *services.FeedbackStatusService
	queryOptionBuilder *QueryOptionBuilder
}

func NewFeedbackStatusHandler(s *services.FeedbackStatusService, qb *QueryOptionBuilder) *FeedbackStatusHandler {
	return &FeedbackStatusHandler{service: s, queryOptionBuilder: qb}
}

// CREATE
func (h *FeedbackStatusHandler) CreateFeedbackStatus(ctx *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.CreateFeedbackStatus(services.CreateFeedbackStatusParam{Name: req.Name})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create feedback_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "feedback_status created successfully", item)
}

// GET (list)
func (h *FeedbackStatusHandler) GetFeedbackStatuses(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get feedback_statuses", err.Error())
		return
	}
	items, total, err := h.service.GetFeedbackStatuses(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get feedback_statuses", err.Error())
		return
	}
	utils.PaginationResponse(ctx, items, option.Pagination.Page, option.Pagination.PageSize, total)
}

// GET /:id (single)
func (h *FeedbackStatusHandler) GetFeedbackStatus(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	item, err := h.service.GetFeedbackStatus(uint(id64))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "feedback_status not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get feedback_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "feedback_status retrieved successfully", item)
}

// UPDATE /:id
func (h *FeedbackStatusHandler) UpdateFeedbackStatus(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.UpdateFeedbackStatus(uint(id64), services.UpdateFeedbackStatusParam{Name: req.Name})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "feedback_status not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update feedback_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "feedback_status updated successfully", item)
}

// DELETE /:id (single)
func (h *FeedbackStatusHandler) DeleteFeedbackStatus(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	if err := h.service.DeleteFeedbackStatus(uint(id64)); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete feedback_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "feedback_status deleted successfully", gin.H{"id": uint(id64)})
}

// DELETE "" (bulk by ids)
func (h *FeedbackStatusHandler) DeleteFeedbackStatuses(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required,min=1"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	affected, err := h.service.DeleteFeedbackStatuses(req.IDs)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete feedback_statuses", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "feedback_statuses deleted successfully", gin.H{"deleted": affected})
}

// implement CRUDHandler

func (h *FeedbackStatusHandler) Create(ctx *gin.Context) {
	h.CreateFeedbackStatus(ctx)
}

func (h *FeedbackStatusHandler) List(ctx *gin.Context) {
	h.GetFeedbackStatuses(ctx)
}

func (h *FeedbackStatusHandler) Get(ctx *gin.Context) {
	h.GetFeedbackStatus(ctx)
}

func (h *FeedbackStatusHandler) Update(ctx *gin.Context) {
	h.UpdateFeedbackStatus(ctx)
}

func (h *FeedbackStatusHandler) DeleteMany(ctx *gin.Context) {
	h.DeleteFeedbackStatuses(ctx)
}

func (h *FeedbackStatusHandler) Delete(ctx *gin.Context) {
	h.DeleteFeedbackStatus(ctx)
}
