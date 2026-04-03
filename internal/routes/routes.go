package routes

import (
	"github.com/gin-gonic/gin"

	"pesayangu/internal/handlers"
)

func Register(router *gin.Engine, authHandler *handlers.AuthHandler, expenseHandler *handlers.ExpenseHandler, authMW gin.HandlerFunc) {
	api := router.Group("/api/v1")

	authRoutes := api.Group("/auth")
	authRoutes.POST("/register", authHandler.Register)
	authRoutes.POST("/login", authHandler.Login)

	expenses := api.Group("/expenses")
	expenses.Use(authMW)
	expenses.GET("", expenseHandler.List)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}
