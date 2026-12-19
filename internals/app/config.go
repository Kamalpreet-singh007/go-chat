package app

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DbUrl         string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Printf("no .env file found, relying on OS environment")
		return nil, err
	}
	Port := os.Getenv("PORT")

	postgres_user := os.Getenv("POSTGRES_USER")
	postgres_password := os.Getenv("POSTGRES_PASSWORD")
	postgres_db := os.Getenv("POSTGRES_DB")
	postgres_port := os.Getenv("POSTGRES_PORT")
	postgres_host := os.Getenv("POSTGRES_HOST")
	Db_Url := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", postgres_user, postgres_password, postgres_host, postgres_port, postgres_db)

	Redis_Addr := os.Getenv("REDIS_ADDR")
	Redis_Password := os.Getenv("REDIS_PASSWORD")
	redis_db_raw := os.Getenv("REDIS_DB")
	Redis_DB := 0
	if redis_db_raw != "" {
		var err error
		Redis_DB, err = strconv.Atoi(redis_db_raw)
		if err != nil {
			return nil, fmt.Errorf("REDIS_DB must be an integer, got %q: %w", redis_db_raw, err)
		}
	}
	if Port == "" {
		Port = "8080"
	}
	if postgres_user == "" {
		return nil, fmt.Errorf("POSTGRES_USER is not set")
	}
	if postgres_password == "" {
		return nil, fmt.Errorf("POSTGRES_PASSWORD is not set")
	}
	if postgres_db == "" {
		return nil, fmt.Errorf("POSTGRES_DB is not set")
	}
	if postgres_port == "" {
		return nil, fmt.Errorf("POSTGRES_PORT is not set")
	}
	if postgres_host == "" {
		return nil, fmt.Errorf("POSTGRES_HOST is not set")
	}
	if Redis_Addr == "" {
		return nil, fmt.Errorf("REDIS_URL is not set")
	}

	return &Config{
		Port:          Port,
		DbUrl:         Db_Url,
		RedisAddr:     Redis_Addr,
		RedisPassword: Redis_Password,
		RedisDB:       Redis_DB,
	}, nil

}
