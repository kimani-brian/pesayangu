package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pesayangu/internal/auth"
	"pesayangu/internal/middleware"
)

type ExpenseHandler struct{}

func NewExpenseHandler() *ExpenseHandler {
	return &ExpenseHandler{}
}

func (h *ExpenseHandler) List(c *gin.Context) {
	claimsValue, exists := c.Get(middleware.UserClaimsKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing auth context"})
		return
	}

	claims, ok := claimsValue.(*auth.Claims)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid auth context"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Protected expenses endpoint",
		"user": gin.H{
			"userId": claims.UserID,
			"email":  claims.Email,
		},
		"expenses": []any{},
	})
}
