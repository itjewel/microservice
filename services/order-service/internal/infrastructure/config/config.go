package config

import (
	"fmt"
	"os"
)

type Config struct {
	ServerPort            string
	DBHost                string
	DBPort                string
	DBUser                string
	DBPassword            string
	DBName                string
	DBSSLMode             string
	JWTSecret             string
	PaymentServiceGRPCAddr string
	RabbitMQURL           string
}

func Load() *Config {
	return &Config{
		ServerPort: getEnv("SERVER_PORT", "8084"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "order_db"),
		DBSSLMode:  getEnv("DB_SSL_MODE", "disable"),
		JWTSecret:              getEnv("JWT_SECRET", "your-secret-key"),
		PaymentServiceGRPCAddr: getEnv("PAYMENT_SERVICE_GRPC_ADDR", "localhost:9083"),
		RabbitMQURL:            getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
	}
}

func (c *Config) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
