package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"auth_service/config"
	
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

type RedisRepo struct {
	client *redis.Client
}

func (r *RedisRepo) Client() *redis.Client {
	return r.client
}

type PostgresRepo struct {
	DB *sql.DB
}

func InitPostgres(cfg config.Config) (*PostgresRepo, error) {
	port := cfg.PostgresPort
	if port == 0 {
		port = 5432 // дефолтный порт
	}
	fmt.Println(cfg.PostgresPassword)
	fmt.Println(cfg.PostgresUser)
	fmt.Println(cfg.PostgresDB, "\n\n\n")
	fmt.Println("=============================")
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.PostgresUser,
		cfg.PostgresPassword,
		cfg.PostgresHost, // обычно "localhost"
		port,
		cfg.PostgresDB,
	)
	fmt.Println(dsn)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open db %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping db %w", err)
	}
	log.Println("connected to postgres\n\n\n\n")

	return &PostgresRepo{db}, nil
}

func InitRedis(cfg config.Config) *RedisRepo {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       0,
	})

	ctx, canсel := context.WithTimeout(context.Background(), 5*time.Second)
	defer canсel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Ошибка подключения к Redis: %v", err)
	}
	log.Println("Подключение к Redis успешно")
	return &RedisRepo{rdb}
}
