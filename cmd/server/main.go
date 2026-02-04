package main

import (
	"auth_service/config"
	"auth_service/db"
	"auth_service/db/postgres"
	"auth_service/db/redis"
	"auth_service/internal/handler"
	"auth_service/internal/service"

	//"database/sql"

	//"context"
	"fmt"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	cfg := config.Load()

	redisClient := db.InitRedis(cfg)
	fmt.Printf("Type %T", redisClient)
	postgresClient, err := db.InitPostgres(cfg)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Type %T", postgresClient)
	pgUser := postgres.NewUserRepo(postgresClient)
	redisUser := redis.NewRedisRepository(redisClient)
	serviceUser := service.NewUserService(pgUser, redisUser)
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:8000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))
	h := handler.NewHandler(serviceUser) // создание юзера

	r.POST("/api/registr", h.RegisterUser)

	r.POST("api/login", h.Login)

	r.POST("/api/refresh", h.Refresh)

	r.POST("api/logout", h.Logout)

	if err := r.Run(cfg.ServerAddress); err != nil {
		fmt.Printf("Не удалось запустить сервер: %v\n", err)
	}
}
