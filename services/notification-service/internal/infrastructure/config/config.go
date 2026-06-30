package config

import (
	"fmt"
	"os"
)

type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig
	JWT       JWTConfig
	SMTP      SMTPConfig
	SMS       SMSConfig
	Push      PushConfig
	RabbitMQ  RabbitMQConfig
}

type RabbitMQConfig struct {
	URL string
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type JWTConfig struct {
	Secret string
}

type SMTPConfig struct {
	Host string
	Port string
	From string
}

type SMSConfig struct {
	APIKey    string
	APISecret string
	FromPhone string
}

type PushConfig struct {
	FCMServerKey string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8085"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			DBName:   getEnv("DB_NAME", "notification_db"),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "your-secret-key"),
		},
		SMTP: SMTPConfig{
			Host: getEnv("SMTP_HOST", "smtp.example.com"),
			Port: getEnv("SMTP_PORT", "587"),
			From: getEnv("SMTP_FROM", "noreply@example.com"),
		},
		SMS: SMSConfig{
			APIKey:    getEnv("SMS_API_KEY", "sms-api-key"),
			APISecret: getEnv("SMS_API_SECRET", "sms-api-secret"),
			FromPhone: getEnv("SMS_FROM_PHONE", "+1234567890"),
		},
		Push: PushConfig{
			FCMServerKey: getEnv("FCM_SERVER_KEY", "fcm-server-key-placeholder"),
		},
		RabbitMQ: RabbitMQConfig{
			URL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		},
	}
}

func (c *DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
