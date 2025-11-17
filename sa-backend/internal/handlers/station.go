package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type StationHandler struct {
	service            *services.StationService
	queryOptionBuilder *QueryOptionBuilder
}

func NewStationHandler(s *services.StationService, qb *QueryOptionBuilder) *StationHandler {
	return &StationHandler{service: s, queryOptionBuilder: qb}
}

// CREATE
func (h *StationHandler) CreateStation(ctx *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required"`
		Province string `json:"province" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.CreateStation(services.CreateStationParam{
		Name:     req.Name,
		Province: req.Province,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create station", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "station created successfully", item)
}

// LIST
func (h *StationHandler) GetStations(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get stations", err.Error())
		return
	}

	if p := ctx.Query("province"); p != "" {
		items, total, err := h.service.GetStationsByProvince(p, option)
		if err != nil {
			utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get stations", err.Error())
			return
		}
		utils.PaginationResponse(ctx, items, option.Pagination.Page, option.Pagination.PageSize, total)
		return
	}

	items, total, err := h.service.GetStations(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get stations", err.Error())
		return
	}
	utils.PaginationResponse(ctx, items, option.Pagination.Page, option.Pagination.PageSize, total)
}

// GET /:id
func (h *StationHandler) GetStation(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	item, err := h.service.GetStation(uint(id64))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "station not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get station", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "station retrieved successfully", item)
}

// PATCH /:id
func (h *StationHandler) UpdateStation(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	var req struct {
		Name     *string `json:"name"`
		Province *string `json:"province"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.UpdateStation(uint(id64), services.UpdateStationParam{
		Name:     req.Name,
		Province: req.Province,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "station not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update station", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "station updated successfully", item)
}

// DELETE /:id
func (h *StationHandler) DeleteStation(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	if err := h.service.DeleteStation(uint(id64)); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete station", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "station deleted successfully", gin.H{"id": uint(id64)})
}

// DELETE (bulk)
func (h *StationHandler) DeleteStations(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required,min=1"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	deleted, err := h.service.DeleteStations(req.IDs)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete stations", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "stations deleted successfully", gin.H{"deleted": deleted})
}

// implement CRUDHandler

func (h *StationHandler) Create(ctx *gin.Context) {
	h.CreateStation(ctx)
}

func (h *StationHandler) List(ctx *gin.Context) {
	h.GetStations(ctx)
}

func (h *StationHandler) Get(ctx *gin.Context) {
	h.GetStation(ctx)
}

func (h *StationHandler) Update(ctx *gin.Context) {
	h.UpdateStation(ctx)
}

func (h *StationHandler) DeleteMany(ctx *gin.Context) {
	h.DeleteStations(ctx)
}

func (h *StationHandler) Delete(ctx *gin.Context) {
	h.DeleteStation(ctx)
}
