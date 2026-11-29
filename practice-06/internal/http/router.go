package httpapi

import (
	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// BuildRouter создаёт HTTP-роутер приложения
func BuildRouter(database *gorm.DB) *chi.Mux {
	r := chi.NewRouter()

	// Создаём обработчики
	h := NewHandlers(database)

	// Проверка состояния сервера
	r.Get("/health", h.Health)

	// Создание пользователя
	r.Post("/users", h.CreateUser)

	// Создание заметки с тегами
	r.Post("/notes", h.CreateNote)

	// Получение заметки по ID с автором и тегами
	r.Get("/notes/{id}", h.GetNoteByID)

	return r
}
