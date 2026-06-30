// @title User Service API
// @version 1.0
// @description User profile management microservice
// @host localhost:8082
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter "Bearer {token}" (include the word Bearer and a space before your token)
package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/microservice-project/user-service/internal/application/service"
	"github.com/microservice-project/user-service/internal/infrastructure/config"
	"github.com/microservice-project/user-service/internal/infrastructure/migration"
	"github.com/microservice-project/user-service/internal/infrastructure/persistence"
	httpServer "github.com/microservice-project/user-service/internal/interfaces/http"
	"github.com/microservice-project/user-service/internal/interfaces/http/handler"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})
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

	userRepo := persistence.NewPostgresUserRepository(db)
	addressRepo := persistence.NewPostgresAddressRepository(db)

	userService := service.NewUserService(userRepo, addressRepo)

	userHandler := handler.NewUserHandler(userService)

	router := httpServer.NewRouter(userHandler, cfg.JWTSecret)

	log.Printf("User Service starting on port %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
