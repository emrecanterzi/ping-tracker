package config

import (
	"errors"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DBConnString   string
	PORT           string
	JWT_SECRET     string
	WorkerPoolSize int
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, err
	}

	WorkerPoolSize, err := strconv.Atoi(os.Getenv("WORKER_POOL_SIZE"))
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		DBConnString:   os.Getenv("DB_CONN_STRING"),
		PORT:           os.Getenv("PORT"),
		JWT_SECRET:     os.Getenv("JWT_SECRET"),
		WorkerPoolSize: WorkerPoolSize,
	}

	if cfg.DBConnString == "" || cfg.PORT == "" || cfg.JWT_SECRET == "" || cfg.WorkerPoolSize == 0 {
		return nil, errors.New("environment variables are not set")
	}

	return cfg, nil
}
