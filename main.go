package main

import (
	"log"
	"os"
	pg "url/database"
	"url/path"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize PostgreSQL
	db, err := pg.Pg()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()
	log.Println("Connected to PostgreSQL successfully!")

	// Initialize Gin
	router := gin.Default()

	// Register routes
	path.RegisterRoutes(router, db)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // default port
	}

	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
