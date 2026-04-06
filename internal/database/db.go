package database

import (
	"fmt"
	"log"
	"url-shortener/internal/config"
	entity "url-shortener/internal/entities"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(dbConfig *config.DBConfig) *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		dbConfig.Host,
		dbConfig.User,
		dbConfig.Password,
		dbConfig.Name,
		dbConfig.Port)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database")
	}

	db.AutoMigrate(&entity.URL{})
	return db
}
