package config

import (
	"github.com/DeMarDeXis/VProj/internal/storage/postgres"
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	Env                    string `yaml:"env" env:"APP_ENV" env-default:"local"`
	HTTPServer             `yaml:"http_server"`
	postgres.StorageConfig `yaml:"db"`
}

type HTTPServer struct {
	Address      string        `yaml:"address" env-default:"localhost:"`
	Port         int           `yaml:"port" env-default:"8080"`
	Timeout      time.Duration `yaml:"timeout" env-default:"4s"`
	IdleTimeout  time.Duration `yaml:"idle_timeout" env-default:"60s"`
	ReadTimeout  time.Duration `yaml:"read_timeout" env-default:"5s"`
	WriteTimeout time.Duration `yaml:"write_timeout" env-default:"5s"`
}

// InitConfig load config for app.
// main ".env" have priority over ".env.local" forever
func InitConfig(configPath string) *Config {
	var cfg Config

	_ = godotenv.Load(".env")

	if configPath == "" {
		configPath = os.Getenv("CONFIG_PATH")
	}

	envFile := ""
	switch configPath {
	case "./config/local.yaml":
		envFile = ".local.env"
	case "./config/dev.yaml":
		envFile = ".dev.env"

	}

	if envFile != "" {
		if err := godotenv.Overload(envFile); err != nil {
			log.Printf("Warning: failed to load %s: %v", envFile, err)
		}
	}

	if configPath != "" {
		if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
			log.Printf("Achtung: failed to read cfg file: %v", err)
		}
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		log.Fatalf("Error reading environment variables: %v", err)
	}

	return &cfg
}
