package handler

import (
	"context"
	"net/http"

	"auth_service/internal/dto"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	UserService UserService
}

type UserService interface {
	RegisterUser(ctx context.Context, user *dto.RegisterUserInput) error
	Auth(ctx context.Context, in *dto.LoginInPut) (*dto.Tokens, error)
	Refresh(ctx context.Context, refreshToken *string) (*dto.Tokens, error)
	Logout(ctx context.Context, refreshToken *string) error
}

func NewHandler(userService UserService) *Handler {
	return &Handler{
		UserService: userService,
	}
}

func (h *Handler) RegisterUser(c *gin.Context) {
	var user dto.RegisterUserInput

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx := c.Request.Context()
	if err := h.UserService.RegisterUser(ctx, &user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
}

func (h *Handler) Login(c *gin.Context) {
	var loginUser dto.LoginInPut

	if err := c.ShouldBindJSON(&loginUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx := c.Request.Context()
	tokens, err := h.UserService.Auth(ctx, &loginUser)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.SetCookie("refresh_token", tokens.Refresh, 0*0.5*1800, "/", "", true, true)

	c.JSON(http.StatusOK, gin.H{"access": tokens.Access})
}

func (h *Handler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tokens, err := h.UserService.Refresh(c.Request.Context(), &refreshToken)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.SetCookie("refresh_token", tokens.Refresh, 0*0.5*1800, "/", "", true, true)
	c.JSON(http.StatusOK, gin.H{"access": tokens.Access})
}

func (h *Handler) Logout(c *gin.Context) {
	refreshToken, _ := c.Cookie("refresh_token")
	err := h.UserService.Logout(c.Request.Context(), &refreshToken)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	c.JSON(http.StatusOK, gin.H{"message": "Logout success"})
}
