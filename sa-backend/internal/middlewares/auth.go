package middlewares

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mairuu/sa-backend/internal/services"
	"github.com/mairuu/sa-backend/pkg/utils"
)

type AuthMiddleware struct {
	authService *services.AuthService
}

func NewAuthMiddleware(authService *services.AuthService) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
	}
}

func (m *AuthMiddleware) authHandler(required bool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if ctx.GetBool("authenticated") {
			ctx.Next()
			return
		}

		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			if required {
				utils.ErrorResponse(ctx, http.StatusUnauthorized, "missing authorization header", nil)
				ctx.Abort()
				return
			}
			ctx.Next()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			utils.ErrorResponse(ctx, http.StatusUnauthorized, "invalid authorization header", nil)
			ctx.Abort()
			return
		}

		token := strings.TrimSpace(parts[1])
		userID, err := m.authService.ValidateToken(token)
		if err != nil {
			utils.ErrorResponse(ctx, http.StatusUnauthorized, "invalid jwt token", nil)
			ctx.Abort()
			return
		}

		ctx.Set("user_id", userID)
		ctx.Set("authenticated", true)
		ctx.Next()
	}
}

func (m *AuthMiddleware) RequiredAuth() gin.HandlerFunc {
	return m.authHandler(true)
}

func (m *AuthMiddleware) OptionalAuth() gin.HandlerFunc {
	return m.authHandler(false)
}
