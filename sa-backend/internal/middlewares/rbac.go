// internal/middlewares/rbac.go
package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type RBACMiddleware struct {
	rbacService *services.RBACService
}

func NewRBACMiddleware(rbacService *services.RBACService) *RBACMiddleware {
	return &RBACMiddleware{
		rbacService: rbacService,
	}
}

// RequirePermission checks if the authenticated user has the required permission
func (m *RBACMiddleware) RequirePermission(resource, action string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, exists := ctx.Get("user_id")
		if !exists {
			utils.ErrorResponse(ctx, http.StatusUnauthorized, "user not authenticated", nil)
			ctx.Abort()
			return
		}

		uid, ok := userID.(uint)
		if !ok {
			utils.ErrorResponse(ctx, http.StatusInternalServerError, "invalid user id", nil)
			ctx.Abort()
			return
		}

		hasPermission, err := m.rbacService.CheckPermission(uid, resource, action)
		if err != nil {
			utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to check permission", err.Error())
			ctx.Abort()
			return
		}

		if !hasPermission {
			utils.ErrorResponse(ctx, http.StatusForbidden, "insufficient permissions", nil)
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}

// RequireRole checks if the authenticated user has any of the required roles
func (m *RBACMiddleware) RequireRole(roleNames ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, exists := ctx.Get("user_id")
		if !exists {
			utils.ErrorResponse(ctx, http.StatusUnauthorized, "user not authenticated", nil)
			ctx.Abort()
			return
		}

		uid, ok := userID.(uint)
		if !ok {
			utils.ErrorResponse(ctx, http.StatusInternalServerError, "invalid user id", nil)
			ctx.Abort()
			return
		}

		hasRole, err := m.rbacService.CheckRoles(uid, roleNames)
		if err != nil {
			utils.ErrorResponse(ctx, http.StatusInternalServerError, "failed to check roles", err.Error())
			ctx.Abort()
			return
		}

		if !hasRole {
			utils.ErrorResponse(ctx, http.StatusForbidden, "insufficient role", nil)
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}
