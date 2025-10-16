package config

import (
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL string
	Port        int
}

func NewConfig() *Config {
	port, _ := strconv.Atoi(os.Getenv("PORT"))
	return &Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        port,
	}
}