package config

import "os"

type Config struct {
	Port              string
	ProductServiceURL string
	OrderServiceURL   string
	UserServiceURL    string
	JWTSecret         string
}

func Load() *Config {
	return &Config{
		Port:              getEnv("PORT", "8080"),
		ProductServiceURL: getEnv("PRODUCT_SERVICE_URL", "http://localhost:8081"),
		OrderServiceURL:   getEnv("ORDER_SERVICE_URL", "http://localhost:8082"),
		UserServiceURL:    getEnv("USER_SERVICE_URL", "http://localhost:8083"),
		JWTSecret:         getEnv("JWT_SECRET", "gocommerce-dev-secret-change-in-prod"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
