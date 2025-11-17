package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type RouteHandler struct {
	service            *services.RouteService
	queryOptionBuilder *QueryOptionBuilder
}

func NewRouteHandler(s *services.RouteService, qb *QueryOptionBuilder) *RouteHandler {
	return &RouteHandler{service: s, queryOptionBuilder: qb}
}

// CREATE
func (h *RouteHandler) CreateRoute(ctx *gin.Context) {
	var req struct {
		OriginID      uint    `json:"origin_id" binding:"required"`
		DestinationID uint    `json:"destination_id" binding:"required"`
		DistanceKM    float64 `json:"distance_km" binding:"required"`
		DurationHours float64 `json:"duration_hours" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	item, err := h.service.CreateRoute(services.CreateRouteParam{
		OriginID:      req.OriginID,
		DestinationID: req.DestinationID,
		DistanceKM:    req.DistanceKM,
		DurationHours: req.DurationHours,
	})
	if err != nil {
		// map validation เป็น 400
		switch err {
		case services.ErrSameStation, services.ErrInvalidDistance, services.ErrInvalidDuration:
			utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid route data", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create route", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusCreated, "route created successfully", item)
}

// LIST
func (h *RouteHandler) GetRoutes(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get routes", err.Error())
		return
	}
	items, total, err := h.service.GetRoutes(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get routes", err.Error())
		return
	}
	utils.PaginationResponse(ctx, items, option.Pagination.Page, option.Pagination.PageSize, total)
}

// GET /:id
func (h *RouteHandler) GetRoute(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	item, err := h.service.GetRoute(uint(id64))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "route not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get route", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "route retrieved successfully", item)
}

// PATCH /:id
func (h *RouteHandler) UpdateRoute(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	var req struct {
		OriginID      *uint    `json:"origin_id"`
		DestinationID *uint    `json:"destination_id"`
		DistanceKM    *float64 `json:"distance_km"`
		DurationHours *float64 `json:"duration_hours"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	if req.OriginID == nil && req.DestinationID == nil && req.DistanceKM == nil && req.DurationHours == nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "no fields to update", "provide at least one field")
		return
	}

	item, err := h.service.UpdateRoute(uint(id64), services.UpdateRouteParam{
		OriginID:      req.OriginID,
		DestinationID: req.DestinationID,
		DistanceKM:    req.DistanceKM,
		DurationHours: req.DurationHours,
	})
	if err != nil {
		switch err {
		case services.ErrSameStation, services.ErrInvalidDistance, services.ErrInvalidDuration:
			utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid route data", err.Error())
			return
		case gorm.ErrRecordNotFound:
			utils.ErrorResponse(ctx, http.StatusNotFound, "route not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update route", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "route updated successfully", item)
}

// DELETE /:id
func (h *RouteHandler) DeleteRoute(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	if err := h.service.DeleteRoute(uint(id64)); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete route", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "route deleted successfully", gin.H{"id": uint(id64)})
}

func (h *RouteHandler) DeleteRoutes(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required,min=1"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	n, err := h.service.DeleteRoutes(req.IDs)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete routes", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "routes deleted successfully", gin.H{"deleted": n})
}

// implement CRUDHandler

func (h *RouteHandler) Create(ctx *gin.Context) {
	h.CreateRoute(ctx)
}

func (h *RouteHandler) List(ctx *gin.Context) {
	h.GetRoutes(ctx)
}

func (h *RouteHandler) Get(ctx *gin.Context) {
	h.GetRoute(ctx)
}

func (h *RouteHandler) Update(ctx *gin.Context) {
	h.UpdateRoute(ctx)
}

func (h *RouteHandler) DeleteMany(ctx *gin.Context) {
	h.DeleteRoutes(ctx)
}

func (h *RouteHandler) Delete(ctx *gin.Context) {
	h.DeleteRoute(ctx)
}
