// @title Subscription Service API
// @version 1.0
// @description REST API for managing user subscriptions

// @host localhost:8080
// @BasePath /

package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/gin-gonic/gin"

	"sub_service/internal/middleware"
	"sub_service/internal/subscription"
	"sub_service/pkg/db"

	_ "sub_service/docs"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func loadConfig() map[string]string {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Error loading .env file")
	}

	cfg := map[string]string{
		"host":     os.Getenv("POSTGRES_HOST"),
		"port":     os.Getenv("5432"),
		"user":     os.Getenv("POSTGRES_USER"),
		"password": os.Getenv("POSTGRES_PASSWORD"),
		"dbname":   os.Getenv("POSTGRES_DB"),
		"sslmode":  os.Getenv("POSTGRES_SSLMODE"),
	}
	return cfg
}

func main() {
	cfg := loadConfig()

	postgres, err := db.NewPostgres(cfg)
	if err != nil {
		log.Fatal("Failed to connect to DB:", err)
	}
	defer postgres.Pool.Close()

	r := gin.Default()
	r.Use(middleware.Logger())
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"msg": "pong"})
	})
	repo := subscription.NewRepository(postgres.Pool)
	handler := subscription.NewHandler(repo)
	handler.RegisterRoutes(r)

	log.Println("Server running on port 8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
