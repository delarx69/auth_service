package redis

import (
	"context"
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
	value, err := r.db.Client().Get(ctx, *key).Result()
	if err != nil {
		return "", err
	}
	return value, nil
}

func (r *RedisRepository) Set(ctx context.Context, key *string, value *[]byte, ttl time.Duration) error {
	err := r.db.Client().Set(ctx, *key, *value, ttl).Err()
	if err != nil {
		return err
	}
	return nil
}

func (r *RedisRepository) Del(ctx context.Context, key *string) error {
	err := r.db.Client().Del(ctx, *key).Err()
	if err != nil {
		return err
	}
	return nil
}
