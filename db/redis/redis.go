package redis

import (
	"context"
	"fmt"
	"log"
	"time"

	"auth_service/db"
)

type RedisRepository struct {
	db *db.RedisRepo
}

func NewRedisRepository(redisDb *db.RedisRepo) *RedisRepository {
	return &RedisRepository{db: redisDb}
}

func (r *RedisRepository) Get(ctx context.Context, key *string) (string, error) {
	fmt.Println("OKAK")
	value, err := r.db.Client().Get(ctx, *key).Result()
	if err != nil {
		return "", err
	}
	return value, nil
}

func (r *RedisRepository) Set(ctx context.Context, key *string, value *[]byte, ttl time.Duration) error {
	fmt.Println("REDIS SET = \n")
	fmt.Println(key)
	fmt.Println(*value)
	err := r.db.Client().Set(ctx, *key, *value, ttl).Err()
	if err != nil {
		log.Fatal("Redis SET ERROR: ", err)
		log.Fatal(err)
		return err
	}
	fmt.Println("Redis SET OK")
	return nil
}

func (r *RedisRepository) Del(ctx context.Context, key *string) error {
	fmt.Println("key is = " + *key)
	err := r.db.Client().Del(ctx, *key).Err()
	if err != nil {
		fmt.Println("Я сюда зашел! Ошибка есть")
		return err
	}
	fmt.Println("Всё хорошо, без ошибки!")
	return nil
}
