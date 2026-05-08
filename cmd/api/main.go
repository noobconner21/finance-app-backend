package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/noobconner21/finance-app/internal/api/handlers"
	"github.com/noobconner21/finance-app/internal/database"
	// "github.com/noobconner21/finance-app/internal/models"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error to load .env file")
	}

	database.InitSupabase()
	router := gin.Default()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H {
			"message": "StatusOK",
		})
	})

	router.POST("/transaction", handlers.CreateTransaction)

	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server")
	}
}
