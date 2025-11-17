package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
	"gorm.io/gorm"
)

type AuthHandler struct {
	authService *services.AuthService
	userService *services.UserService
}

func NewAuthHandler(authService *services.AuthService, userService *services.UserService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userService: userService,
	}
}

func (h *AuthHandler) Login(ctx *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	token, user, err := h.authService.Login(services.LoginParam{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		if err.Error() == "invalid credentials" {
			utils.ErrorResponse(ctx, http.StatusUnauthorized, "invalid email or password", nil)
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "login failed", err.Error())
		return
	}

	response := gin.H{
		"token": token,
		"user":  user,
	}

	utils.SuccessResponse(ctx, http.StatusOK, "login successful", response)
}

func (h *AuthHandler) Register(ctx *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	user, err := h.userService.CreateUser(services.CreateUserParam{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			utils.ErrorResponse(ctx, http.StatusConflict, "email already exists", nil)
			return
		}
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "registration failed", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusCreated, "registration successful", user)
}
