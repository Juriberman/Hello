package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
	"gorm.io/gorm"
)

type VehicleStatusHandler struct {
	service            *services.VehicleStatusService
	queryOptionBuilder *QueryOptionBuilder
}

func NewVehicleStatusHandler(s *services.VehicleStatusService, qb *QueryOptionBuilder) *VehicleStatusHandler {
	return &VehicleStatusHandler{service: s, queryOptionBuilder: qb}
}

// CREATE
func (h *VehicleStatusHandler) CreateVehicleStatus(ctx *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.CreateVehicleStatus(services.CreateVehicleStatusParam{Name: req.Name})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create vehicle_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "vehicle_status created successfully", item)
}

// GET (list)
func (h *VehicleStatusHandler) GetVehicleStatuses(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get vehicle_statuses", err.Error())
		return
	}
	items, total, err := h.service.GetVehicleStatuses(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get vehicle_statuses", err.Error())
		return
	}
	utils.PaginationResponse(ctx, items, option.Pagination.Page, option.Pagination.PageSize, total)
}

// GET /:id (single)
func (h *VehicleStatusHandler) GetVehicleStatus(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	item, err := h.service.GetVehicleStatus(uint(id64))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "vehicle_status not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get vehicle_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "vehicle_status retrieved successfully", item)
}

// UPDATE /:id
func (h *VehicleStatusHandler) UpdateVehicleStatus(ctx *gin.Context) {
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
	item, err := h.service.UpdateVehicleStatus(uint(id64), services.UpdateVehicleStatusParam{Name: req.Name})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "vehicle_status not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update vehicle_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "vehicle_status updated successfully", item)
}

// DELETE /:id (single)
func (h *VehicleStatusHandler) DeleteVehicleStatus(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	if err := h.service.DeleteVehicleStatus(uint(id64)); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete vehicle_status", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "vehicle_status deleted successfully", gin.H{"id": uint(id64)})
}

// DELETE "" (bulk by ids)
func (h *VehicleStatusHandler) DeleteVehicleStatuses(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required,min=1"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	affected, err := h.service.DeleteVehicleStatuses(req.IDs)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete vehicle_statuses", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "vehicle_statuses deleted successfully", gin.H{"deleted": affected})
}

// implement CRUDHandler

func (h *VehicleStatusHandler) Create(ctx *gin.Context) {
	h.CreateVehicleStatus(ctx)
}

func (h *VehicleStatusHandler) List(ctx *gin.Context) {
	h.GetVehicleStatuses(ctx)
}

func (h *VehicleStatusHandler) Get(ctx *gin.Context) {
	h.GetVehicleStatus(ctx)
}

func (h *VehicleStatusHandler) Update(ctx *gin.Context) {
	h.UpdateVehicleStatus(ctx)
}

func (h *VehicleStatusHandler) DeleteMany(ctx *gin.Context) {
	h.DeleteVehicleStatuses(ctx)
}

func (h *VehicleStatusHandler) Delete(ctx *gin.Context) {
	h.DeleteVehicleStatus(ctx)
}
