package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type FeedbackHandler struct {
	queryOptionBuilder *QueryOptionBuilder
	feedbackService    *services.FeedbackService
}

func NewFeedbackHandler(feedbackService *services.FeedbackService, queryOptionBuilder *QueryOptionBuilder) *FeedbackHandler {
	return &FeedbackHandler{
		queryOptionBuilder: queryOptionBuilder,
		feedbackService:    feedbackService,
	}
}

func (h *FeedbackHandler) CreateFeedback(ctx *gin.Context) {
	var req struct {
		Name            string `json:"name"            binding:"required"`
		Email           string `json:"email"           binding:"required"`
		Phonenumber     string `json:"phonenumber"     binding:"required"`
		FeedbackDetails string `json:"feedback_details" binding:"required"`

		BookingID        *uint  `json:"booking_id"`    // nullable
		LicensePlate     string `json:"license_plate"` // optional
		FeedbackTypeName string `json:"feedback_type_name" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	row, err := h.feedbackService.CreateFeedback(services.CreateFeedbackParam{
		Name:             req.Name,
		Email:            req.Email,
		Phonenumber:      req.Phonenumber,
		FeedbackDetails:  req.FeedbackDetails,
		BookingID:        req.BookingID,
		LicensePlate:     req.LicensePlate,
		FeedbackTypeName: req.FeedbackTypeName,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create feedback", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "feedback created successfully", row)
}

func (h *FeedbackHandler) GetFeedback(ctx *gin.Context) {
	id, ok := h.getIDFromParam(ctx)
	if !ok {
		return
	}
	row, err := h.feedbackService.GetFeedback(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get feedback", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "feedback retrieved successfully", row)
}

func (h *FeedbackHandler) GetFeedbacks(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to build query options", err.Error())
		return
	}
	rows, total, err := h.feedbackService.GetFeedbacks(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to get feedbacks", err.Error())
		return
	}
	utils.PaginationResponse(ctx, rows, option.Pagination.Page, option.Pagination.PageSize, total)
}

func (h *FeedbackHandler) UpdateFeedback(ctx *gin.Context) {
	id, ok := h.getIDFromParam(ctx)
	if !ok {
		return
	}
	var req struct {
		Name            *string `json:"name"`
		Email           *string `json:"email"`
		Phonenumber     *string `json:"phonenumber"`
		FeedbackDetails *string `json:"feedback_details"`

		BookingID        *uint   `json:"booking_id"`
		LicensePlate     *string `json:"license_plate"`
		FeedbackTypeName *string `json:"feedback_type_name"`
		FeedbackStatusID *uint   `json:"feedback_status_id"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	row, err := h.feedbackService.UpdateFeedback(id, services.UpdateFeedbackParam{
		Name:             req.Name,
		Email:            req.Email,
		Phonenumber:      req.Phonenumber,
		FeedbackDetails:  req.FeedbackDetails,
		BookingID:        req.BookingID,
		LicensePlate:     req.LicensePlate,
		FeedbackTypeName: req.FeedbackTypeName,
		FeedbackStatusID: req.FeedbackStatusID,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update feedback", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "feedback updated successfully", row)
}

func (h *FeedbackHandler) DeleteFeedback(ctx *gin.Context) {
	id, ok := h.getIDFromParam(ctx)
	if !ok {
		return
	}
	if err := h.feedbackService.DeleteFeedback(id); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete feedback", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "feedback deleted successfully", nil)
}

func (h *FeedbackHandler) DeleteFeedbacks(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	if err := h.feedbackService.DeleteFeedbacks(req.IDs); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete feedbacks", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "feedbacks deleted successfully", nil)
}

func (h *FeedbackHandler) getIDFromParam(ctx *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return 0, false
	}
	return uint(id), true
}

func (h *FeedbackHandler) Create(ctx *gin.Context) {
	h.CreateFeedback(ctx)
}
func (h *FeedbackHandler) List(ctx *gin.Context) {
	h.GetFeedbacks(ctx)
}
func (h *FeedbackHandler) Get(ctx *gin.Context) {
	h.GetFeedback(ctx)
}
func (h *FeedbackHandler) Update(ctx *gin.Context) {
	h.UpdateFeedback(ctx)
}
func (h *FeedbackHandler) DeleteMany(ctx *gin.Context) {
	h.DeleteFeedbacks(ctx)
}
func (h *FeedbackHandler) Delete(ctx *gin.Context) {
	h.DeleteFeedback(ctx)
}
