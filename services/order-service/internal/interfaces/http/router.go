package http

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/microservice-project/order-service/docs"
	"github.com/microservice-project/order-service/internal/interfaces/http/handler"
	"github.com/microservice-project/order-service/internal/interfaces/http/middleware"
)

func NewRouter(orderHandler *handler.OrderHandler, authMiddleware *middleware.AuthMiddleware) *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "order-service"})
	})

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api/v1")
	api.Use(authMiddleware.Authenticate())
	{
		orders := api.Group("/orders")
		{
			orders.POST("", orderHandler.CreateOrder)
			orders.GET("/:id", orderHandler.GetOrderByID)
			orders.GET("/user/:userId", orderHandler.GetOrdersByUserID)
			orders.PUT("/:id/status", orderHandler.UpdateOrderStatus)
			orders.PUT("/:id/cancel", orderHandler.CancelOrder)
			orders.GET("/:id/items", orderHandler.GetOrderItems)
		}
	}

	return router
}
