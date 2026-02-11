package service

import (
	"auth_service/internal/domain"
	"auth_service/internal/dto"
	"auth_service/internal/model"
	"context"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo  domain.UserRepository
	redisRepo domain.RedisRepo
}

func NewUserService(userRepo domain.UserRepository, redisRepo domain.RedisRepo) *UserService {
	return &UserService{userRepo: userRepo, redisRepo: redisRepo}
}

func (s *UserService) RegisterUser(ctx context.Context, user *dto.RegisterUserInput) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	entity := &model.UserEntity{
		Login:      user.Login,
		Password:   string(hashed),
		Email:      user.Email,
		Username:   user.Username,
		Age:        user.Age,
		FirstName:  user.FirstName,
		SecondName: user.SecondName,
		LastName:   user.LastName,
	}
	return s.userRepo.CreateUserTx(ctx, entity)
}
