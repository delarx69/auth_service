package domain

import (
	"context"
	"time"

	"auth_service/internal/model"
)

type UserRepository interface {
	CreateUserTx(ctx context.Context, user *model.UserEntity) error
	FindByLogin(ctx context.Context, login string) (string, error)
}

type RedisRepo interface {
	Set(ctx context.Context, key *string, value *[]byte, ttl time.Duration) error
	Get(ctx context.Context, key *string) (string, error)
	Del(ctx context.Context, key *string) error
}
