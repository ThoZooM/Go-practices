package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"github.com/ThoZooM/Go-practices/practice-06/internal/db"
	httpapi "github.com/ThoZooM/Go-practices/practice-06/internal/http"
	"github.com/ThoZooM/Go-practices/practice-06/internal/models"
)

func main() {
	// Загружаем настройки из .env
	if err := godotenv.Load(); err != nil {
		log.Println(".env not found, using environment variables")
	}

	// Подключаемся к PostgreSQL через GORM
	database := db.Connect()

	// Закрываем соединения при завершении работы
	sqlDB, err := database.DB()
	if err != nil {
		log.Fatal("get sql.DB: ", err)
	}
	defer sqlDB.Close()

	// Автоматическая миграция моделей
	if err := database.AutoMigrate(
		&models.User{},
		&models.Note{},
		&models.Tag{},
	); err != nil {
		log.Fatal("migrate: ", err)
	}

	log.Println("Database migration completed successfully")

	// Создаём HTTP-роутер
	router := httpapi.BuildRouter(database)

	// Запускаем сервер
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
