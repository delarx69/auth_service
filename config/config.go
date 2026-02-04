package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerAddress    string
	RedisAddr        string
	RedisPassword    string
	PostgresHost     string
	PostgresPort     int
	PostgresUser     string
	PostgresDB       string
	PostgresPassword string
	SecretKey        string
}

func Load() Config {
	// Получаем абсолютный путь к корню проекта
	projectRoot, err := filepath.Abs("../..")
	if err != nil {
		fmt.Println("Error getting project root:", err)

	}

	envPath := filepath.Join(projectRoot, ".env")

	err = godotenv.Load(envPath)
	if err != nil {
		fmt.Println("Error loading .env file:", err)

	}

	// Загружаем .env файл
	if err != nil {
		fmt.Println("Error loading .env file")
	}
	port, err := strconv.Atoi(os.Getenv("PG_PORT"))
	if err != nil {
		// можно поставить дефолтный порт, если переменная пуста или некорректная
		fmt.Println("Invalid PG_PORT, using default 5432")
		port = 5432
	}
	return Config{
		os.Getenv("SERVER_ADDR"),
		os.Getenv("REDIS_ADDR"),
		os.Getenv("REDIS_PASSWORD"),
		os.Getenv("PG_HOST"),
		port,
		os.Getenv("PG_USER"),
		os.Getenv("PG_DATABASE"),
		os.Getenv("PG_PASSWORD"),
		os.Getenv("SECRET_KEY"),
	}
}
