package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type UserHandler struct {
	queryOptionBuilder *QueryOptionBuilder
	userService        *services.UserService
	bookingService     *services.BookingService
}

func NewUserHandler(userService *services.UserService, queryOptionBuilder *QueryOptionBuilder, bookingService *services.BookingService) *UserHandler {
	return &UserHandler{
		queryOptionBuilder: queryOptionBuilder,
		userService:        userService,
		bookingService:     bookingService,
	}
}

func (h *UserHandler) CreateUser(ctx *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	user, err := h.userService.CreateUser(services.CreateUserParam{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to create user", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusCreated, "user created sucessfully", user)
}

func (h *UserHandler) GetUser(ctx *gin.Context) {
	id, ok := h.getUserIDFromParam(ctx)
	if !ok {
		return
	}

	user, err := h.userService.GetUser(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get user", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "user retrieved sucessfully", user)
}

func (h *UserHandler) GetUsers(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get users", err.Error())
		return
	}

	users, total, err := h.userService.GetUsers(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get users", err.Error())
		return
	}

	utils.PaginationResponse(ctx, users, option.Pagination.Page, option.Pagination.PageSize, total)
}

func (h *UserHandler) UpdateUser(ctx *gin.Context) {
	id, ok := h.getUserIDFromParam(ctx)
	if !ok {
		return
	}

	var req struct {
		Email    string `json:"email" binding:"email"`
		Password string `json:"password"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	user, err := h.userService.UpdateUser(id, services.UpdateUserParam{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get user", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "user updated sucessfully", user)
}

func (h *UserHandler) DeleteUser(ctx *gin.Context) {
	id, ok := h.getUserIDFromParam(ctx)
	if !ok {
		return
	}

	if err := h.userService.DeleteUser(id); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete user", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "user deleted sucessfully", nil)
}

func (h *UserHandler) DeleteUsers(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	if err := h.userService.DeleteUsers(req.IDs); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to delete users", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "users deleted sucessfully", nil)
}

func (h *UserHandler) GetProfile(ctx *gin.Context) {
	id := h.getUserIDFromContext(ctx)

	profile, err := h.userService.GetProfile(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get profile", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "profile retrieved sucessfully", profile)
}

func (h *UserHandler) UpdateProfile(ctx *gin.Context) {
	id := h.getUserIDFromContext(ctx)

	var req services.UpdateProfileParam
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	profile, err := h.userService.UpdateProfile(id, req)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to update profile", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "profile updated sucessfully", profile)
}

func (h *UserHandler) GetBookings(ctx *gin.Context) {
	id := h.getUserIDFromContext(ctx)

	bookings, err := h.bookingService.GetBookingsByUserID(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "unable to get user bookings", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "user bookings sucessfully", bookings)
}

func (h *UserHandler) getUserIDFromParam(ctx *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid id", err.Error())
		return 0, false
	}
	return uint(id), true
}

func (h *UserHandler) getUserIDFromContext(ctx *gin.Context) uint {
	return ctx.GetUint("user_id")
}

// implement CRUDHandler

func (h *UserHandler) Create(ctx *gin.Context) {
	h.CreateUser(ctx)
}

func (h *UserHandler) List(ctx *gin.Context) {
	h.GetUsers(ctx)
}

func (h *UserHandler) Get(ctx *gin.Context) {
	h.GetUser(ctx)
}

func (h *UserHandler) Update(ctx *gin.Context) {
	h.UpdateUser(ctx)
}

func (h *UserHandler) DeleteMany(ctx *gin.Context) {
	h.DeleteUsers(ctx)
}

func (h *UserHandler) Delete(ctx *gin.Context) {
	h.DeleteUser(ctx)
}
