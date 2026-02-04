package service

import (
	"auth_service/internal/dto"
	"auth_service/internal/model"
	"context"
	"time"

	"golang.org/x/crypto/bcrypt"
)

//type UserService struct {
//	UserRepo  *postgres.UserRepo
//	RedisRepo *redis.RedisRepository
//}

type UserService struct {
	userRepo  UserRepo
	redisRepo RedisRepo
}

type UserRepo interface {
	LoginUser(ctx context.Context, username *dto.LoginInPut) (string, error)
	CreateUserTx(ctx context.Context, user *model.UserEntity) error
}

type RedisRepo interface {
	Set(ctx context.Context, key *string, value *[]byte, ttl time.Duration) error
	Get(ctx context.Context, key *string) (string, error)
	Del(ctx context.Context, key *string) error
}

//func NewUserService(userService *postgres.UserRepo, redisRepo *redis.RedisRepository) *UserService {
//	return &UserService{userRepo: userRepo, redisRepo: redisRepo}
//}

func NewUserService(userRepo UserRepo, redisRepo RedisRepo) *UserService {
	return &UserService{userRepo: userRepo, redisRepo: redisRepo}
}

func (s *UserService) RegisterUser(ctx context.Context, user *dto.RegisterUserInput) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	entity := &model.UserEntity{
		Username:  user.Login,
		Password:  string(hashed),
		Email:     user.Email,
		Age:       user.Age,
		FirstName: user.FirstName,
		LastName:  user.LastName,
	}
	return s.userRepo.CreateUserTx(ctx, entity)
}
