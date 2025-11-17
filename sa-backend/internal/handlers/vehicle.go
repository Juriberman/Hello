package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
	"gorm.io/gorm"
)

type VehicleHandler struct {
	service            *services.VehicleService
	queryOptionBuilder *QueryOptionBuilder
}

func NewVehicleHandler(s *services.VehicleService, qb *QueryOptionBuilder) *VehicleHandler {
	return &VehicleHandler{service: s, queryOptionBuilder: qb}
}

// CREATE
func (h *VehicleHandler) CreateVehicle(ctx *gin.Context) {
	var req struct {
		LicensePlate     string `json:"license_plate" binding:"required"`
		Model            string `json:"model"          binding:"required"`
		TypeID           uint   `json:"type_id"        binding:"required"`
		StatusID         uint   `json:"status_id"      binding:"required"`
		CurrentStationID *uint  `json:"current_station_id"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.CreateVehicle(services.CreateVehicleParam{
		LicensePlate:     req.LicensePlate,
		Model:            req.Model,
		TypeID:           req.TypeID,
		StatusID:         req.StatusID,
		CurrentStationID: req.CurrentStationID,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create vehicle", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "vehicle created successfully", item)
}

// GET list
func (h *VehicleHandler) GetVehicles(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get vehicles", err.Error())
		return
	}
	items, total, err := h.service.GetVehicles(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get vehicles", err.Error())
		return
	}
	utils.PaginationResponse(ctx, items, option.Pagination.Page, option.Pagination.PageSize, total)
}

// GET /:id
func (h *VehicleHandler) GetVehicle(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	item, err := h.service.GetVehicle(uint(id64))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "vehicle not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get vehicle", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "vehicle retrieved successfully", item)
}

// UPDATE /:id
func (h *VehicleHandler) UpdateVehicle(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	var req struct {
		LicensePlate     *string `json:"license_plate"`
		Model            *string `json:"model"`
		TypeID           *uint   `json:"type_id"`
		StatusID         *uint   `json:"status_id"`
		CurrentStationID *uint   `json:"current_station_id"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.UpdateVehicle(uint(id64), services.UpdateVehicleParam{
		LicensePlate:     req.LicensePlate,
		Model:            req.Model,
		TypeID:           req.TypeID,
		StatusID:         req.StatusID,
		CurrentStationID: req.CurrentStationID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "vehicle not found", err.Error())
			return
		}
		if err == services.ErrVehicleStatusChangeNotAllowed {
			utils.ErrorResponse(ctx, http.StatusConflict, "cannot change vehicle status while it is in service", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update vehicle", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "vehicle updated successfully", item)
}

// DELETE /:id
func (h *VehicleHandler) DeleteVehicle(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	if err := h.service.DeleteVehicle(uint(id64)); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete vehicle", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "vehicle deleted successfully", gin.H{"id": uint(id64)})
}

// DELETE bulk ""
func (h *VehicleHandler) DeleteVehicles(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required,min=1"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	affected, err := h.service.DeleteVehicles(req.IDs)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete vehicles", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "vehicles deleted successfully", gin.H{"deleted": affected})
}

// implement CRUDHandler

func (h *VehicleHandler) Create(ctx *gin.Context) {
	h.CreateVehicle(ctx)
}

func (h *VehicleHandler) List(ctx *gin.Context) {
	h.GetVehicles(ctx)
}

func (h *VehicleHandler) Get(ctx *gin.Context) {
	h.GetVehicle(ctx)
}

func (h *VehicleHandler) Update(ctx *gin.Context) {
	h.UpdateVehicle(ctx)
}

func (h *VehicleHandler) DeleteMany(ctx *gin.Context) {
	h.DeleteVehicles(ctx)
}

func (h *VehicleHandler) Delete(ctx *gin.Context) {
	h.DeleteVehicle(ctx)
}
