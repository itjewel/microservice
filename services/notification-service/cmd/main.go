// @title Notification Service API
// @version 1.0
// @description Notification microservice with email, SMS, and push support
// @host localhost:8085
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter "Bearer {token}" (include the word Bearer and a space before your token)

package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"
	"github.com/microservice-project/notification-service/internal/application/service"
	"github.com/microservice-project/notification-service/internal/domain/repository"
	"github.com/microservice-project/notification-service/internal/domain/valueobject"
	"github.com/microservice-project/notification-service/internal/infrastructure/config"
	"github.com/microservice-project/notification-service/internal/infrastructure/migration"
	"github.com/microservice-project/notification-service/internal/infrastructure/persistence"
	"github.com/microservice-project/notification-service/internal/infrastructure/rabbitmq"
	"github.com/microservice-project/notification-service/internal/infrastructure/sender"
	httpInterface "github.com/microservice-project/notification-service/internal/interfaces/http"
	"github.com/microservice-project/notification-service/internal/interfaces/http/handler"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	db, err := gorm.Open(postgres.Open(cfg.Database.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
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

	notificationRepo := persistence.NewPostgresNotificationRepository(db)
	templateRepo := persistence.NewPostgresTemplateRepository(db)

	senders := map[valueobject.Channel]repository.NotificationSender{
		valueobject.ChannelEmail: sender.NewEmailSender(cfg.SMTP.Host, cfg.SMTP.Port, cfg.SMTP.From),
		valueobject.ChannelSMS:   sender.NewSMSSender(cfg.SMS.APIKey, cfg.SMS.APISecret, cfg.SMS.FromPhone),
		valueobject.ChannelPush:  sender.NewPushSender(cfg.Push.FCMServerKey),
	}

	notificationService := service.NewNotificationService(notificationRepo, templateRepo, senders)

	// --- RabbitMQ: Start consumer for events ---
	consumer, err := rabbitmq.NewConsumer(cfg.RabbitMQ.URL, notificationService)
	if err != nil {
		log.Printf("[WARNING] Could not connect to RabbitMQ: %v", err)
		log.Println("[WARNING] Event-driven notifications will not work")
	} else {
		defer consumer.Close()
		ctx := context.Background()
		if err := consumer.Start(ctx); err != nil {
			log.Printf("[WARNING] Failed to start RabbitMQ consumer: %v", err)
		} else {
			log.Println("[RabbitMQ] Consumer started - listening for events")
		}
	}

	notificationHandler := handler.NewNotificationHandler(notificationService)
	router := httpInterface.NewRouter(notificationHandler, cfg.JWT.Secret)

	log.Printf("Notification Service starting on port %s", cfg.Server.Port)
	if err := router.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
