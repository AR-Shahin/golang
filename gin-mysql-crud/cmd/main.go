package main

import (
	"gin-mysql-crud/config"
	"gin-mysql-crud/internal/models"
	"gin-mysql-crud/routes"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()
	config.DB.AutoMigrate(&models.Category{}, &models.Product{})

	r := gin.Default()
	routes.RegisterRoutes(r)

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Server running on http://localhost:%s", port)
	r.Run(":" + port)
}
