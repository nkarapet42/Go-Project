package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"sub_service/pkg/db"
)

func loadConfig() map[string]string {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("config")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatal("Error loading config file:", err)
	}

	cfg := map[string]string{
		"host":     viper.GetString("database.host"),
		"port":     viper.GetString("database.port"),
		"user":     viper.GetString("database.user"),
		"password": viper.GetString("database.password"),
		"dbname":   viper.GetString("database.dbname"),
		"sslmode":  viper.GetString("database.sslmode"),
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
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"msg": "pong"})
	})

	log.Println("Server running on port 8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
