package main

import (
	"net/http"
	"os"
	"url-shortener/internal/config"
	"url-shortener/internal/database"
	"url-shortener/internal/database/cache"
	"url-shortener/internal/handler"
	repository "url-shortener/internal/repositories"
	"url-shortener/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../../.env")
	_ = godotenv.Load(".env.local")
	dbConfig := config.LoadDBConfig(&config.DBConfig{
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     os.Getenv("DB_NAME"),
	})
	if dbConfig == nil {
		panic("Failed to load DB config")
	}
	db := database.Connect(dbConfig)
	if db == nil {
		panic("Failed to connect to database")
	}

	redisConfig := config.RedisConfig{
		Host:     os.Getenv("REDIS_HOST"),
		Port:     os.Getenv("REDIS_PORT"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	}
	redisClient := cache.NewRedisClient(&redisConfig)

	logger, err := zap.NewProduction()
	if err != nil {
		panic("Failed to create logger")
	}

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})

	config := config.LoadConfig(os.Getenv("PORT"), os.Getenv("URL_PREFIX"))
	if config == nil {
		panic("Failed to load config")
	}

	repoUrl := repository.NewURLRepository(db)

	urlHandler := handler.NewURLHandler(service.NewURLService(config, repoUrl, redisClient, logger))

	urlHandler.RegisterRoutes(r)

	r.Run(":" + config.Port)

}
