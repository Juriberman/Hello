package handlers

import (
	"net/http"
	"strconv"

	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type VehicleTypeHandler struct {
	vehicleTypeService *services.VehicleTypeService
	queryOptionBuilder *QueryOptionBuilder
}

func NewVehicleTypeHandler(vehicleTypeService *services.VehicleTypeService, queryOptionBuilder *QueryOptionBuilder) *VehicleTypeHandler {
	return &VehicleTypeHandler{
		vehicleTypeService: vehicleTypeService,
		queryOptionBuilder: queryOptionBuilder,
	}
}

func (h *VehicleTypeHandler) CreateVehicleType(ctx *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	item, err := h.vehicleTypeService.CreateVehicleType(services.CreateVehicleTypeParam{
		Name: req.Name,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create vehicle_type", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusCreated, "vehicle_type created sucessfully", item)
}

func (h *VehicleTypeHandler) GetVehicleTypes(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get vehicle_types", err.Error())
		return
	}

	users, total, err := h.vehicleTypeService.GetVehicleTypes(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get vehicle_types", err.Error())
		return
	}

	utils.PaginationResponse(ctx, users, option.Pagination.Page, option.Pagination.PageSize, total)
}

func (h *VehicleTypeHandler) GetVehicleType(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	item, err := h.vehicleTypeService.GetVehicleType(uint(id64))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "vehicle_type not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get vehicle_type", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "vehicle_type retrieved successfully", item)
}

func (h *VehicleTypeHandler) UpdateVehicleType(ctx *gin.Context) {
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
	item, err := h.vehicleTypeService.UpdateVehicleType(uint(id64), services.UpdateVehicleTypeParam{Name: req.Name})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "vehicle_type not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update vehicle_type", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "vehicle_type updated successfully", item)
}

func (h *VehicleTypeHandler) DeleteVehicleType(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	if err := h.vehicleTypeService.DeleteVehicleType(uint(id64)); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete vehicle_type", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "vehicle_type deleted successfully", gin.H{"id": uint(id64)})
}

func (h *VehicleTypeHandler) DeleteVehicleTypes(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required,min=1"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	affected, err := h.vehicleTypeService.DeleteVehicleTypes(req.IDs)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete vehicle_types", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "vehicle_types deleted successfully", gin.H{"deleted": affected})
}

// implement CRUDHandler

func (h *VehicleTypeHandler) Create(ctx *gin.Context) {
	h.CreateVehicleType(ctx)
}

func (h *VehicleTypeHandler) List(ctx *gin.Context) {
	h.GetVehicleTypes(ctx)
}

func (h *VehicleTypeHandler) Get(ctx *gin.Context) {
	h.GetVehicleType(ctx)
}

func (h *VehicleTypeHandler) Update(ctx *gin.Context) {
	h.UpdateVehicleType(ctx)
}

func (h *VehicleTypeHandler) DeleteMany(ctx *gin.Context) {
	h.DeleteVehicleTypes(ctx)
}

func (h *VehicleTypeHandler) Delete(ctx *gin.Context) {
	h.DeleteVehicleType(ctx)
}
