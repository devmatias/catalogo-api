package config

import "os"

type Config struct {
	PostgresDSN string
	RedisAddr   string
	RabbitMQURL string
	JWTSecret   string
	Port        string
}

func Load() Config {
	return Config{
		PostgresDSN: getEnv("POSTGRES_DSN", "postgres://postgres:catalogo123@localhost:5432/catalogo?sslmode=disable"),
		RedisAddr:   getEnv("REDIS_ADDR", "localhost:6379"),
		RabbitMQURL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		JWTSecret:   getEnv("JWT_SECRET", "troque-essa-chave-em-producao"),
		Port:        getEnv("PORT", "8080"),
	}
}

func getEnv(chave, padrao string) string {
	if valor := os.Getenv(chave); valor != "" {
		return valor
	}
	return padrao
}
