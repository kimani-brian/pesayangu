package app

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"pesayangu/internal/auth"
	"pesayangu/internal/config"
	"pesayangu/internal/db"
	"pesayangu/internal/handlers"
	"pesayangu/internal/middleware"
	"pesayangu/internal/repository"
	"pesayangu/internal/routes"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	pool, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer pool.Close()

	jwtManager, err := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiresIn)
	if err != nil {
		return fmt.Errorf("create jwt manager: %w", err)
	}

	userRepo := repository.NewUserRepository(pool)
	authHandler := handlers.NewAuthHandler(userRepo, jwtManager)
	expenseHandler := handlers.NewExpenseHandler()
	authMW := middleware.AuthRequired(jwtManager)

	router := gin.Default()
	routes.Register(router, authHandler, expenseHandler, authMW)

	return router.Run(":" + cfg.Port)
}
