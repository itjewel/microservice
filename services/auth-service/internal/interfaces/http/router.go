package http

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/microservice-project/auth-service/docs"
	"github.com/microservice-project/auth-service/internal/interfaces/http/handler"
	"github.com/microservice-project/auth-service/internal/interfaces/http/middleware"
)

func NewRouter(authHandler *handler.AuthHandler, authMiddleware *middleware.AuthMiddleware) *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "auth-service"})
	})

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := router.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
			auth.GET("/validate", authHandler.ValidateToken)
		}

		protected := v1.Group("/protected")
		protected.Use(authMiddleware.Authenticate())
		{
			protected.GET("/profile", func(c *gin.Context) {
				userID, _ := c.Get("user_id")
				email, _ := c.Get("email")
				role, _ := c.Get("role")
				c.JSON(200, gin.H{
					"user_id": userID,
					"email":   email,
					"role":    role,
				})
			})
		}
	}

	return router
}
