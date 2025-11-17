package middlewares

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type CORSMiddleware struct {
	handler gin.HandlerFunc
}

func NewCORSMiddleware() *CORSMiddleware {
	cfg := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization"},
		AllowCredentials: true,
		AllowAllOrigins:  true,
		MaxAge:           12 * time.Hour,
	}

	return &CORSMiddleware{
		handler: cors.New(cfg),
	}
}

func (m *CORSMiddleware) CORS() gin.HandlerFunc {
	return m.handler
}
