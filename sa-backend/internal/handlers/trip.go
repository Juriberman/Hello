package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type TripHandler struct {
	service            *services.TripService
	queryOptionBuilder *QueryOptionBuilder
}

func NewTripHandler(s *services.TripService, qb *QueryOptionBuilder) *TripHandler {
	return &TripHandler{service: s, queryOptionBuilder: qb}
}

// helper
func parseRFC3339(ctx *gin.Context, s string) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid departure_timestamp (expect RFC3339)", err.Error())
		return time.Time{}, false
	}
	return t, true
}

// CREATE
func (h *TripHandler) CreateTrip(ctx *gin.Context) {
	var req struct {
		RouteID            uint    `json:"route_id" binding:"required"`
		VehicleID          uint    `json:"vehicle_id" binding:"required"`
		DepartureTimestamp string  `json:"departure_timestamp" binding:"required"`
		BasePrice          float64 `json:"base_price" binding:"required"`
		SeatCount          int     `json:"seat_count" binding:"required"`

		DriverIDs   []uint `json:"driver_ids"`
		AttendantID *uint  `json:"attendant_id"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	ts, ok := parseRFC3339(ctx, req.DepartureTimestamp)
	if !ok {
		return
	}

	item, err := h.service.CreateTrip(services.CreateTripParam{
		RouteID:            req.RouteID,
		VehicleID:          req.VehicleID,
		DepartureTimestamp: ts,
		BasePrice:          req.BasePrice,
		SeatCount:          req.SeatCount,
		DriverIDs:          req.DriverIDs,
		AttendantID:        req.AttendantID,
	})
	if err != nil {
		switch {
		case err == services.ErrTripOverlap:
			utils.ErrorResponse(ctx, http.StatusConflict, "vehicle has overlapping trips in that time window", err.Error())
			return
		case err == services.ErrVehicleCurrentStationUnset:
			utils.ErrorResponse(ctx, http.StatusConflict, "vehicle has no current station set", err.Error())
			return
		case err == services.ErrVehicleOriginMismatch:
			utils.ErrorResponse(ctx, http.StatusConflict, "vehicle is not at the route's origin station", err.Error())
			return
		case err == gorm.ErrRecordNotFound:
			utils.ErrorResponse(ctx, http.StatusNotFound, "resource not found", err.Error())
			return
		default:
			utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to create trip", err.Error())
			return
		}
	}

	utils.SuccessResponse(ctx, http.StatusCreated, "trip created successfully", item)
}

// LIST
func (h *TripHandler) GetTrips(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get trips", err.Error())
		return
	}
	items, total, err := h.service.GetTrips(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get trips", err.Error())
		return
	}
	utils.PaginationResponse(ctx, items, option.Pagination.Page, option.Pagination.PageSize, total)
}

// GET /:id
func (h *TripHandler) GetTrip(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	item, err := h.service.GetTrip(uint(id64))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(ctx, http.StatusNotFound, "trip not found", err.Error())
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get trip", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "trip retrieved successfully", item)
}

// PATCH /:id
func (h *TripHandler) UpdateTrip(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	var req struct {
		RouteID            *uint    `json:"route_id"`
		VehicleID          *uint    `json:"vehicle_id"`
		DepartureTimestamp *string  `json:"departure_timestamp"`
		BasePrice          *float64 `json:"base_price"`
		SeatCount          *int     `json:"seat_count"`
		DriverIDs          []uint   `json:"driver_ids"`
		AttendantID        *uint    `json:"attendant_id"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	// แปลงเวลา ถ้าผู้ใช้ส่งมา
	var departAt *time.Time
	if req.DepartureTimestamp != nil {
		ts, ok := parseRFC3339(ctx, *req.DepartureTimestamp)
		if !ok {
			return // parseRFC3339 จะตอบ error
		}
		departAt = &ts
	}

	item, err := h.service.UpdateTrip(uint(id64), services.UpdateTripParam{
		RouteID:            req.RouteID,
		VehicleID:          req.VehicleID,
		DepartureTimestamp: departAt,
		BasePrice:          req.BasePrice,
		SeatCount:          req.SeatCount,
	})
	if err != nil {
		switch {
		case err == services.ErrTripOverlap:
			utils.ErrorResponse(ctx, http.StatusConflict, "vehicle has overlapping trips in that time window", err.Error())
			return
		case err == services.ErrVehicleCurrentStationUnset:
			utils.ErrorResponse(ctx, http.StatusConflict, "vehicle has no current station set", err.Error())
			return
		case err == services.ErrVehicleOriginMismatch:
			utils.ErrorResponse(ctx, http.StatusConflict, "vehicle is not at the route's origin station", err.Error())
			return
		case err == services.ErrNoFieldsToUpdate:
			utils.ErrorResponse(ctx, http.StatusBadRequest, "no fields to update", err.Error())
		case err == gorm.ErrRecordNotFound:
			utils.ErrorResponse(ctx, http.StatusNotFound, "trip not found", err.Error())
			return
		case err == services.ErrTripUpdateNotAllowed:
			utils.ErrorResponse(ctx, http.StatusConflict, "trip can be updated only when status is 'scheduled'", err.Error())
			return
		default:
			utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to update trip", err.Error())
			return
		}
	}
	if len(req.DriverIDs) > 0 || req.AttendantID != nil {
		err := h.service.ReplaceTripStaff(services.ReplaceTripStaffParam{
			TripID:      uint(id64),
			DriverIDs:   req.DriverIDs,
			AttendantID: req.AttendantID,
		})
		if err != nil {
			utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to update trip staff", err.Error())
			return
		}
	}
	utils.SuccessResponse(ctx, http.StatusOK, "trip updated successfully", item)
}

// DELETE /:id
func (h *TripHandler) DeleteTrip(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	if err := h.service.DeleteTrip(uint(id64)); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete trip", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "trip deleted successfully", gin.H{"id": uint(id64)})
}

// [ADDED] DELETE bulk
func (h *TripHandler) DeleteTrips(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required,min=1"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}
	n, err := h.service.DeleteTrips(req.IDs)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete trips", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "trips deleted successfully", gin.H{"deleted": n})
}

func (h *TripHandler) GetSeatLayout(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}

	item, err := h.service.GetLayout(uint(id64))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get trip-layout", err.Error())
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "trip-layout retrieved successfully", item)
}

// implement CRUDHandler

func (h *TripHandler) Create(ctx *gin.Context) {
	h.CreateTrip(ctx)
}

func (h *TripHandler) List(ctx *gin.Context) {
	h.GetTrips(ctx)
}

func (h *TripHandler) Get(ctx *gin.Context) {
	h.GetTrip(ctx)
}

func (h *TripHandler) Update(ctx *gin.Context) {
	h.UpdateTrip(ctx)
}

func (h *TripHandler) DeleteMany(ctx *gin.Context) {
	h.DeleteTrips(ctx)
}

func (h *TripHandler) Delete(ctx *gin.Context) {
	h.DeleteTrip(ctx)
}

// POST /trips/:id/start
func (h *TripHandler) StartTrip(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	if err := h.service.StartTrip(uint(id64)); err != nil {
		switch {
		case err == gorm.ErrRecordNotFound:
			utils.ErrorResponse(ctx, http.StatusNotFound, "trip not found", err.Error())
		case err == services.ErrVehicleCurrentStationUnset:
			utils.ErrorResponse(ctx, http.StatusConflict, "vehicle has no current station set", err.Error())
		case err == services.ErrVehicleOriginMismatch:
			utils.ErrorResponse(ctx, http.StatusConflict, "vehicle is not at the route's origin station", err.Error())
		case err == services.ErrTripInvalidStatusTransition:
			utils.ErrorResponse(ctx, http.StatusConflict, "trip status transition not allowed", err.Error())
		default:
			utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to start trip", err.Error())
		}
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "trip started; vehicle set to In Service", gin.H{"id": uint(id64)})
}

// POST /trips/:id/complete
func (h *TripHandler) CompleteTrip(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	if err := h.service.CompleteTrip(uint(id64)); err != nil {
		switch {
		case err == gorm.ErrRecordNotFound:
			utils.ErrorResponse(ctx, http.StatusNotFound, "trip not found", err.Error())
		case err == services.ErrTripInvalidStatusTransition:
			utils.ErrorResponse(ctx, http.StatusConflict, "trip status transition not allowed", err.Error())
		default:
			utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to complete trip", err.Error())
		}
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "trip completed; vehicle moved to destination and set Available", gin.H{"id": uint(id64)})
}

func (h *TripHandler) CancelTrip(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return
	}
	if err := h.service.CancelTrip(uint(id64)); err != nil {
		switch {
		case err == gorm.ErrRecordNotFound:
			utils.ErrorResponse(ctx, http.StatusNotFound, "trip not found", err.Error())
		case err == services.ErrTripInvalidStatusTransition:
			utils.ErrorResponse(ctx, http.StatusConflict, "trip status transition not allowed", err.Error())
		default:
			utils.ErrorResponse(ctx, http.StatusBadRequest, "unable to cancel trip", err.Error())
		}
		return
	}
	utils.SuccessResponse(ctx, http.StatusOK, "trip canceled", gin.H{"id": uint(id64)})
}
