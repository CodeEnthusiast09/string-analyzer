package main

import (
	"log"
	"os"

	"github.com/CodeEnthusiast09/string-analyzer/internal/handlers"
	"github.com/CodeEnthusiast09/string-analyzer/internal/router"
	"github.com/CodeEnthusiast09/string-analyzer/internal/services"
	"github.com/CodeEnthusiast09/string-analyzer/internal/store"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
		log.Println("PORT not set, defaulting to 4000")
	}

	ginMode := os.Getenv("GIN_MODE")
	if ginMode == "" {
		ginMode = gin.ReleaseMode
		log.Println("GIN_MODE not set, defaulting to release")
	}
	gin.SetMode(ginMode)

	s := store.NewStore()
	ss := services.NewStringService(s)
	ss.Seed()
	sh := handlers.NewStringHandler(ss)

	r := router.SetupRouter(sh)
	r.SetTrustedProxies(nil)

	log.Printf("Server starting on port %s in %s mode...", port, ginMode)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
