package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
	"gorm.io/gorm"
)

type PaymentHandler struct {
	queryOptionBuilder *QueryOptionBuilder
	service            *services.PaymentService
}

func NewPaymentHandler(b *QueryOptionBuilder, s *services.PaymentService) *PaymentHandler {
	return &PaymentHandler{queryOptionBuilder: b, service: s}
}

// ===== CRUDHandler: Create (POST /api/payments) =====
func (h *PaymentHandler) Create(ctx *gin.Context) {
	var req services.CreatePaymentInput
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.CreatePayment(req)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to create payment", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "payment created successfully", item)
}

// ===== CRUDHandler: List (GET /api/payments) =====
func (h *PaymentHandler) List(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to build query options", err.Error())
		return
	}
	items, total, err := h.service.GetPayments(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get payments", err.Error())
		return
	}
	utils.PaginationResponse(ctx, items, option.Pagination.Page, option.Pagination.PageSize, total)
}

// ===== CRUDHandler: Get (GET /api/payments/:id) =====
func (h *PaymentHandler) Get(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	item, err := h.service.GetPayment(uint(id64))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "payment not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get payment", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "payment retrieved successfully", item)
}

// ===== CRUDHandler: Update (PATCH /api/payments/:id) =====
func (h *PaymentHandler) Update(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	var req services.UpdatePaymentInput
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.UpdatePayment(uint(id64), req)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to update payment", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "payment updated successfully", item)
}

// ===== CRUDHandler: DeleteMany (DELETE /api/payments) =====
type deletePaymentsRequest struct {
	IDs []uint `json:"ids" binding:"required"`
}

func (h *PaymentHandler) DeleteMany(ctx *gin.Context) {
	var req deletePaymentsRequest
	if err := ctx.ShouldBindJSON(&req); err != nil || len(req.IDs) == 0 {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", "ids required")
		return
	}
	if err := h.service.DeletePayments(req.IDs); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete payments", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "payments deleted successfully", gin.H{"deleted": len(req.IDs)})
}

// ===== CRUDHandler: Delete (DELETE /api/payments/:id) =====
func (h *PaymentHandler) Delete(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	if err := h.service.DeletePayment(uint(id64)); err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "payment not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete payment", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "payment deleted successfully", gin.H{"id": id64})
}

func (h *PaymentHandler) CreatePaymentForBooking(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64) // CHANGED
	if err != nil || id64 == 0 {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid booking id", "id must be positive integer")
		return
	}

	var body struct {
		Amount        *float64 `json:"amount"`
		PaymentStatus *string  `json:"payment_status"`
	}
	_ = ctx.ShouldBindJSON(&body)

	in := services.CreatePaymentInput{
		BookingID:     uint(id64),
		Amount:        body.Amount,
		PaymentStatus: body.PaymentStatus,
	}

	item, err := h.service.CreatePayment(in)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to create payment", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "payment created successfully", item)
}

func (h *PaymentHandler) ProcessPayment(ctx *gin.Context) {
	var req services.ProcessPaymentInput
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	err := h.service.ProcessPayment(req)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to processed payment", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "payment processed successfully", nil)
}
