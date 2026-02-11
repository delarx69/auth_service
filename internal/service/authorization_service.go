package service

import (
	"auth_service/config"
	"auth_service/internal/dto"
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func (h *UserService) Auth(ctx context.Context, user *dto.LoginInPut) (*dto.Tokens, error) {
	cfg := config.Load()
	hashedPassword, err := h.userRepo.FindByLogin(ctx, user.Login)
	if err != nil {
		return &dto.Tokens{}, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(user.Password))
	if err != nil {
		return &dto.Tokens{}, errors.New("invalid password")
	}

	access, err := GenerateJWT(user.Login, cfg.SecretKey)

	refresh := "refresh:" + uuid.NewString()
	session := &dto.RefreshSession{
		Username: user.Login,
	}

	data, err := json.Marshal(session)
	err = h.redisRepo.Set(ctx, &refresh, &data, time.Minute*5)
	if err != nil {
		log.Println("Redis SET error:", err)
		return &dto.Tokens{}, err
	}

	var tokens dto.Tokens
	tokens.Access = access
	tokens.Refresh = refresh
	return &tokens, nil
}

func GenerateJWT(login string, secretKey string) (string, error) {
	claims := jwt.MapClaims{
		"sub": login,
		"exp": time.Now().Add(time.Minute * 1).Unix(), // время жизни токена (24 часа)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func (h *UserService) Refresh(ctx context.Context, refreshToken *string) (*dto.Tokens, error) {
	val, err := h.redisRepo.Get(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	var session dto.RefreshSession
	if err = json.Unmarshal([]byte(val), &session); err != nil {
		return nil, err
	}

	newRefreshToken := "refresh:" + uuid.NewString()
	newAccessToken, err := GenerateJWT(session.Username, config.Load().SecretKey)

	if err != nil {
		return nil, err
	}

	_ = h.redisRepo.Del(ctx, &newRefreshToken)

	data, _ := json.Marshal(session)

	_ = h.redisRepo.Set(ctx, &newRefreshToken, &data, time.Minute*5)

	var tokens dto.Tokens
	tokens.Refresh = newRefreshToken
	tokens.Access = newAccessToken
	return &tokens, nil
}

func (h *UserService) Logout(ctx context.Context, refreshToken *string) error {
	err := h.redisRepo.Del(ctx, refreshToken)
	if err != nil {
		return err
	}
	return nil
}
