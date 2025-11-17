package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type RoleHandler struct {
	queryOptionBuilder *QueryOptionBuilder
	roleService        *services.RoleService
}

func NewRoleHandler(roleService *services.RoleService, queryOptionBuilder *QueryOptionBuilder) *RoleHandler {
	return &RoleHandler{
		queryOptionBuilder: queryOptionBuilder,
		roleService:        roleService,
	}
}

func (h *RoleHandler) CreateRole(ctx *gin.Context) {
	var req services.CreateRoleParam
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	role, err := h.roleService.CreateRole(req)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to create role", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusCreated, "role created successfully", role)
}

func (h *RoleHandler) GetRole(ctx *gin.Context) {
	id, ok := h.getRoleIDFromParam(ctx)
	if !ok {
		return
	}

	role, err := h.roleService.GetRole(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusNotFound, "role not found", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "role retrieved successfully", role)
}

func (h *RoleHandler) GetRoles(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to get roles", err.Error())
		return
	}

	roles, total, err := h.roleService.GetRoles(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to get roles", err.Error())
		return
	}

	utils.PaginationResponse(ctx, roles, option.Pagination.Page, option.Pagination.PageSize, total)
}

func (h *RoleHandler) UpdateRole(ctx *gin.Context) {
	id, ok := h.getRoleIDFromParam(ctx)
	if !ok {
		return
	}

	var req services.CreateRoleParam
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	role, err := h.roleService.UpdateRole(id, req)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to update role", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "role updated successfully", role)
}

func (h *RoleHandler) DeleteRole(ctx *gin.Context) {
	id, ok := h.getRoleIDFromParam(ctx)
	if !ok {
		return
	}

	if err := h.roleService.DeleteRole(id); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to delete role", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "role deleted successfully", nil)
}

func (h *RoleHandler) AssignPermissions(ctx *gin.Context) {
	id, ok := h.getRoleIDFromParam(ctx)
	if !ok {
		return
	}

	var req struct {
		PermissionIDs []uint `json:"permission_ids" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	if err := h.roleService.AssignPermissions(id, req.PermissionIDs); err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to assign permissions", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "permissions assigned successfully", nil)
}

func (h *RoleHandler) getRoleIDFromParam(ctx *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid role id", err.Error())
		return 0, false
	}
	return uint(id), true
}
