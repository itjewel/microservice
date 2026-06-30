// @title Payment Service API
// @version 1.0
// @description Payment processing microservice - handles payments, refunds, and payment methods
// @host localhost:8083
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter "Bearer {token}" (include the word Bearer and a space before your token)

package main

import (
	"fmt"
	"log"
	"net"

	"github.com/joho/godotenv"
	"github.com/microservice-project/payment-service/internal/application/service"
	"github.com/microservice-project/payment-service/internal/infrastructure/config"
	"github.com/microservice-project/payment-service/internal/infrastructure/migration"
	"github.com/microservice-project/payment-service/internal/infrastructure/persistence"
	grpcServer "github.com/microservice-project/payment-service/internal/interfaces/grpc"
	httpRouter "github.com/microservice-project/payment-service/internal/interfaces/http"
	"github.com/microservice-project/payment-service/internal/interfaces/http/handler"
	pb "github.com/microservice-project/payment-service/proto/pb"
	"google.golang.org/grpc"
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

	paymentRepo := persistence.NewPostgresPaymentRepository(db)
	paymentMethodRepo := persistence.NewPostgresPaymentMethodRepository(db)
	paymentService := service.NewPaymentService(paymentRepo, paymentMethodRepo)

	// --- gRPC Server ---
	go func() {
		lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
		if err != nil {
			log.Fatalf("failed to listen on gRPC port %s: %v", cfg.GRPCPort, err)
		}

		s := grpc.NewServer()
		pb.RegisterPaymentGrpcServiceServer(s, grpcServer.NewPaymentGrpcServer(paymentService))

		log.Printf("[gRPC] Payment Service gRPC server listening on port %s", cfg.GRPCPort)
		if err := s.Serve(lis); err != nil {
			log.Fatalf("gRPC server failed: %v", err)
		}
	}()

	// --- HTTP Server ---
	paymentHandler := handler.NewPaymentHandler(paymentService)
	router := httpRouter.NewRouter(paymentHandler, cfg.JWTSecret)

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("[HTTP] Payment Service starting on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
