package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type PermissionHandler struct {
	queryOptionBuilder *QueryOptionBuilder
	permissionService  *services.PermissionService
}

func NewPermissionHandler(permissionService *services.PermissionService, queryOptionBuilder *QueryOptionBuilder) *PermissionHandler {
	return &PermissionHandler{
		queryOptionBuilder: queryOptionBuilder,
		permissionService:  permissionService,
	}
}

func (h *PermissionHandler) CreatePermission(ctx *gin.Context) {
	var req services.CreatePermissionParam
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	permission, err := h.permissionService.CreatePermission(req)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to create permission", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusCreated, "permission created successfully", permission)
}

func (h *PermissionHandler) GetPermission(ctx *gin.Context) {
	id, ok := h.getPermissionIDFromParam(ctx)
	if !ok {
		return
	}

	permission, err := h.permissionService.GetPermission(id)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusNotFound, "permission not found", err.Error())
		return
	}

	utils.SuccessResponse(ctx, http.StatusOK, "permission retrieved successfully", permission)
}

func (h *PermissionHandler) GetPermissions(ctx *gin.Context) {
	option, err := h.queryOptionBuilder.Build(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to get permissions", err.Error())
		return
	}

	permissions, total, err := h.permissionService.GetPermissions(option)
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to get permissions", err.Error())
		return
	}

	utils.PaginationResponse(ctx, permissions, option.Pagination.Page, option.Pagination.PageSize, total)
}

func (h *PermissionHandler) getPermissionIDFromParam(ctx *gin.Context) (uint, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		utils.ErrorResponse(ctx, http.StatusBadRequest, "invalid permission id", err.Error())
		return 0, false
	}
	return uint(id), true
}
