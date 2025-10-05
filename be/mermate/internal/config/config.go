package config

import (
	"log"

	"mermate/internal/repositories/mongo"
	"mermate/internal/repositories/redis"
	"mermate/internal/services/ai"
	"mermate/internal/services/auth"
	"mermate/internal/services/user"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Name string `envconfig:"APP_NAME"`
	Port int    `envconfig:"APP_PORT"`
	Host string `envconfig:"APP_HOST"`

	Mongo     mongo.Config `envconfig:"MONGO"`
	Redis     redis.Config `envconfig:"REDIS"`
	Auth      auth.Config  `envconfig:"AUTH"`
	User      user.Config  `envconfig:"USER"`
	AIService ai.Config    `envconfig:"AI_SERVICE"`
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	config := &Config{}

	if err := envconfig.Process("", config); err != nil {
		log.Fatalf("Failed to process env vars: %s", err)
	}

	return config
}
