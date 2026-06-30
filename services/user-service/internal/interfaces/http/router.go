package http

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/microservice-project/user-service/docs"
	"github.com/microservice-project/user-service/internal/interfaces/http/handler"
	"github.com/microservice-project/user-service/internal/interfaces/http/middleware"
)

func NewRouter(userHandler *handler.UserHandler, jwtSecret string) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "user-service"})
	})

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware(jwtSecret))
	{
		users := api.Group("/users")
		{
			users.GET("", userHandler.ListProfiles)
			users.GET("/:id", userHandler.GetProfile)
			users.PUT("/:id", userHandler.UpdateProfile)
			users.DELETE("/:id", userHandler.DeleteProfile)
			users.POST("/:id/address", userHandler.AddAddress)
			users.GET("/:id/addresses", userHandler.GetAddresses)
		}
	}

	return r
}
