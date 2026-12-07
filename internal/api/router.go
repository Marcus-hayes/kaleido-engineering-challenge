package api

import (
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/api/middleware"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/user"
	"github.com/Marcus-hayes/kaleido-engineering-challenge/internal/workorder"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(
	orderHandler *workorder.Handler,
	userHandler *user.Handler,
) *gin.Engine {
	r := gin.New()

	// Middleware should be registered before routes.
	r.Use(gin.Recovery())
	r.Use(middleware.LogMiddleware())

	// Healthcheck
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// Swagger documentation.
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API routes.
	api := r.Group("/api/v1")
	protected := api.Group("/")
	// TODO: Add authn/authz middleware

	// Work Orders
	workOrders := protected.Group("/work-orders")
	{
		workOrders.POST("", orderHandler.Create)
		workOrders.GET("", orderHandler.List)
		workOrders.GET("/:id", orderHandler.Get)
		workOrders.PATCH("/:id", orderHandler.Update)
	}

	// Users
	users := protected.Group("/users")
	{
		users.GET("", userHandler.List)
	}

	return r
}
