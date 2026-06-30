// @title Order Service API
// @version 1.0
// @description Order management microservice with gRPC payment integration and RabbitMQ events
// @host localhost:8084
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter "Bearer {token}" (include the word Bearer and a space before your token)

package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/microservice-project/order-service/internal/application/service"
	"github.com/microservice-project/order-service/internal/infrastructure/config"
	"github.com/microservice-project/order-service/internal/infrastructure/migration"
	"github.com/microservice-project/order-service/internal/infrastructure/grpcclient"
	"github.com/microservice-project/order-service/internal/infrastructure/persistence"
	"github.com/microservice-project/order-service/internal/infrastructure/rabbitmq"
	httpRouter "github.com/microservice-project/order-service/internal/interfaces/http"
	"github.com/microservice-project/order-service/internal/interfaces/http/handler"
	"github.com/microservice-project/order-service/internal/interfaces/http/middleware"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	db, err := gorm.Open(postgres.Open(cfg.GetDSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get underlying sql.DB: %v", err)
	}

	if err := migration.Run(sqlDB); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	// --- gRPC: Connect to Payment Service ---
	paymentClient, err := grpcclient.NewPaymentClient(cfg.PaymentServiceGRPCAddr)
	if err != nil {
		log.Printf("[WARNING] Could not connect to Payment Service gRPC: %v", err)
		log.Println("[WARNING] Orders will be created without payment processing")
	} else {
		defer paymentClient.Close()
		log.Printf("[gRPC] Connected to Payment Service at %s", cfg.PaymentServiceGRPCAddr)
	}

	// --- RabbitMQ: Connect publisher ---
	publisher, err := rabbitmq.NewPublisher(cfg.RabbitMQURL)
	if err != nil {
		log.Printf("[WARNING] Could not connect to RabbitMQ: %v", err)
		log.Println("[WARNING] Events will not be published")
	} else {
		defer publisher.Close()
		log.Println("[RabbitMQ] Publisher connected")
	}

	orderRepo := persistence.NewPostgresOrderRepository(db)
	orderService := service.NewOrderService(orderRepo, paymentClient, publisher)
	orderHandler := handler.NewOrderHandler(orderService)
	authMiddleware := middleware.NewAuthMiddleware(cfg.JWTSecret)

	router := httpRouter.NewRouter(orderHandler, authMiddleware)

	log.Printf("Order Service starting on port %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
