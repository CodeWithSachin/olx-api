package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	Env          string
	DATABASE_URL string
}

func MustLoad() Config {
	godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		panic("PORT is Required")
	}

	env := os.Getenv("ENV")
	if env == "" {
		panic("ENV is Required")
	}

	DBUrl := os.Getenv("DATABASE_URL")
	if env == "" {
		panic("DATABASE_URL is Required")
	}

	return Config{
		Port:         port,
		Env:          env,
		DATABASE_URL: DBUrl,
	}
}
