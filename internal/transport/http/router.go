package http

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"go-crud-api/internal/middleware"
)

func SetupRouter(handler *Handler, logger *slog.Logger) *gin.Engine {
	r := gin.New() // Use New instead of Default to avoid default logger

	r.Use(middleware.RequestID())
	r.Use(middleware.StructuredLogger(logger))
	r.Use(middleware.Recovery())
	r.Use(middleware.SecurityHeaders())

	v1 := r.Group("/api/v1")
	{
		v1.GET("/livez", handler.HealthLive)
		v1.GET("/readyz", handler.HealthReady)

		items := v1.Group("/items")
		{
			items.Use(middleware.AuthStub())
			items.POST("", handler.CreateItem)
			items.GET("", handler.ListItems)
			items.GET("/:id", handler.GetItem)
			items.PUT("/:id", handler.UpdateItem)
			items.DELETE("/:id", handler.DeleteItem)
		}
	}

	return r
}
