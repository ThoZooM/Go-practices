package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"

	"github.com/ThoZooM/Go-practices/practice-08/internal/db"
	"github.com/ThoZooM/Go-practices/practice-08/internal/notes"
)

func main() {
	// Загружаем переменные окружения из .env
	if err := godotenv.Load(); err != nil {
		log.Println(".env not found, using environment variables")
	}

	// Читаем настройки подключения
	uri := getenv("MONGO_URI", "")
	dbName := getenv("MONGO_DB", "pz8")
	addr := getenv("HTTP_ADDR", ":8080")

	if uri == "" {
		log.Fatal("MONGO_URI is not configured")
	}

	// Подключаемся к MongoDB
	deps, err := db.ConnectMongo(context.Background(), uri, dbName)
	if err != nil {
		log.Fatal("mongo connect: ", err)
	}
	defer deps.Client.Disconnect(context.Background())

	// Создаём репозиторий и обработчики заметок
	repo, err := notes.NewRepo(deps.Database)
	if err != nil {
		log.Fatal("notes repo: ", err)
	}

	h := notes.NewHandler(repo)

	// Регистрируем HTTP-маршруты
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Mount("/api/v1/notes", h.Routes())

	// Запускаем HTTP-сервер
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}

// getenv возвращает переменную окружения или значение по умолчанию.
func getenv(key, def string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return def
}
