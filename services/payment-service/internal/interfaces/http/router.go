package http

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/microservice-project/payment-service/docs"
	"github.com/microservice-project/payment-service/internal/interfaces/http/handler"
	"github.com/microservice-project/payment-service/internal/interfaces/http/middleware"
)

func NewRouter(paymentHandler *handler.PaymentHandler, jwtSecret string) *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "payment-service"})
	})

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api/v1")
	api.Use(middleware.AuthMiddleware(jwtSecret))
	{
		payments := api.Group("/payments")
		{
			payments.POST("", paymentHandler.CreatePayment)
			payments.GET("/:id", paymentHandler.GetPaymentByID)
			payments.GET("/user/:userId", paymentHandler.GetPaymentsByUserID)
			payments.POST("/:id/refund", paymentHandler.RefundPayment)
		}

		methods := api.Group("/payment-methods")
		{
			methods.POST("", paymentHandler.CreatePaymentMethod)
			methods.GET("/user/:userId", paymentHandler.GetPaymentMethodsByUserID)
			methods.DELETE("/:id", paymentHandler.DeletePaymentMethod)
		}
	}

	return router
}
