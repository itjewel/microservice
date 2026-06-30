// @title Auth Service API
// @version 1.0
// @description Authentication microservice with JWT tokens
// @host localhost:8081
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter "Bearer {token}" (include the word Bearer and a space before your token)

package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"github.com/microservice-project/auth-service/internal/application/service"
	"github.com/microservice-project/auth-service/internal/infrastructure/migration"
	"github.com/microservice-project/auth-service/internal/infrastructure/config"
	"github.com/microservice-project/auth-service/internal/infrastructure/persistence"
	httpserver "github.com/microservice-project/auth-service/internal/interfaces/http"
	"github.com/microservice-project/auth-service/internal/interfaces/http/handler"
	"github.com/microservice-project/auth-service/internal/interfaces/http/middleware"
	jwtpkg "github.com/microservice-project/auth-service/pkg/jwt"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	gin.SetMode(cfg.Server.Mode)

	db, err := gorm.Open(postgres.Open(cfg.Database.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get underlying sql.DB: %v", err)
	}

	if err := migration.Run(sqlDB); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	userRepo := persistence.NewPostgresUserRepository(db)
	jwtManager := jwtpkg.NewManager(cfg.JWT.SecretKey, cfg.JWT.AccessTokenExpiry, cfg.JWT.RefreshTokenExpiry)
	authService := service.NewAuthService(userRepo, jwtManager)

	authHandler := handler.NewAuthHandler(authService)
	authMiddleware := middleware.NewAuthMiddleware(jwtManager)

	router := httpserver.NewRouter(authHandler, authMiddleware)

	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("Auth service starting on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
