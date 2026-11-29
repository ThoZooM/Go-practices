package db

import (
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect устанавливает подключение к PostgreSQL через GORM
func Connect() *gorm.DB {
	// Получаем параметры подключения из переменной окружения
	dsn := os.Getenv("DB_DSN")

	if dsn == "" {
		log.Fatal("DB_DSN is empty")
	}

	// Открываем подключение через GORM
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatal("connect db: ", err)
	}

	// Получаем стандартный пул соединений database/sql
	sqlDB, err := database.DB()
	if err != nil {
		log.Fatal("get sql.DB: ", err)
	}

	// Настраиваем пул соединений
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("Connected to PostgreSQL via GORM")

	return database
}
