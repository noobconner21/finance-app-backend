package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/noobconner21/finance-app/internal/database"
	"github.com/noobconner21/finance-app/internal/models"
)

func CreateTransaction(c *gin.Context) {
	var input models.CreateTransactionRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input: " + err.Error()})
		return
	}

	taskData := map[string]interface{}{
		"amount":      input.Amount,
		"type":        input.Type,
		"category":    input.Category,
		"description": input.Description,
	}

	_, _, err := database.Client.From("transactions").Insert(taskData, false, "", "", "").Execute()

	if err != nil {

		fmt.Printf("DATABASE ERROR: %v\n", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to save to database",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Transaction recorded successfully",
	})
}
