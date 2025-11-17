package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type RBACHandler struct {
	rbacService *services.RBACService
}

func NewRBACHandler(rbacService *services.RBACService) *RBACHandler {
	return &RBACHandler{
		rbacService: rbacService,
	}
}

func (h *RBACHandler) AssignRolesToUser(ctx *gin.Context) {
	userID, err := strconv.Atoi(ctx.Param("user_id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid user id", err.Error())
		return
	}

	var req struct {
		RoleIDs []uint `json:"role_ids" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	if err := h.rbacService.AssignRolesToUser(uint(userID), req.RoleIDs); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to assign roles", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "roles assigned successfully", nil)
}

func (h *RBACHandler) RemoveRoleFromUser(ctx *gin.Context) {
	userID, err := strconv.Atoi(ctx.Param("user_id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid user id", err.Error())
		return
	}

	roleID, err := strconv.Atoi(ctx.Param("role_id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid role id", err.Error())
		return
	}

	if err := h.rbacService.RemoveRoleFromUser(uint(userID), uint(roleID)); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to remove role", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "role removed successfully", nil)
}

func (h *RBACHandler) GetUserPermissions(ctx *gin.Context) {
	userID, err := strconv.Atoi(ctx.Param("user_id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid user id", err.Error())
		return
	}

	permissions, err := h.rbacService.GetUserPermissions(uint(userID))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to get user permissions", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "user permissions retrieved successfully", permissions)
}
