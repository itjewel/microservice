package http

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/microservice-project/notification-service/docs"
	"github.com/microservice-project/notification-service/internal/interfaces/http/handler"
	"github.com/microservice-project/notification-service/internal/interfaces/http/middleware"
)

func NewRouter(notificationHandler *handler.NotificationHandler, jwtSecret string) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "notification-service"})
	})

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware(jwtSecret))
	{
		notifications := api.Group("/notifications")
		{
			notifications.POST("/send", notificationHandler.SendNotification)
			notifications.GET("/:id", notificationHandler.GetNotification)
			notifications.GET("/user/:userId", notificationHandler.GetUserNotifications)
			notifications.PUT("/:id/read", notificationHandler.MarkAsRead)
		}

		templates := api.Group("/templates")
		{
			templates.POST("", notificationHandler.CreateTemplate)
			templates.GET("", notificationHandler.ListTemplates)
			templates.GET("/:id", notificationHandler.GetTemplate)
		}
	}

	return r
}
