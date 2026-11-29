package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/ThoZooM/Go-practices/practice-06/internal/models"
	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// Handlers содержит подключение к базе данных.
type Handlers struct {
	db *gorm.DB
}

// NewHandlers создаёт обработчики HTTP-запросов.
func NewHandlers(db *gorm.DB) *Handlers {
	return &Handlers{db: db}
}

// Health проверяет работоспособность сервера.
func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

// Структура запроса для создания пользователя.
type createUserReq struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// CreateUser создаёт нового пользователя.
func (h *Handlers) CreateUser(w http.ResponseWriter, r *http.Request) {
	var in createUserReq

	if err := json.NewDecoder(r.Body).Decode(&in); err != nil ||
		in.Name == "" || in.Email == "" {
		writeErr(w, http.StatusBadRequest, "name and email are required")
		return
	}

	user := models.User{
		Name:  in.Name,
		Email: in.Email,
	}

	if err := h.db.WithContext(r.Context()).Create(&user).Error; err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

// Структура запроса для создания заметки.
type createNoteReq struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	UserID  uint     `json:"userId"`
	Tags    []string `json:"tags"`
}

// CreateNote создаёт заметку с тегами.
func (h *Handlers) CreateNote(w http.ResponseWriter, r *http.Request) {
	var in createNoteReq

	if err := json.NewDecoder(r.Body).Decode(&in); err != nil ||
		in.Title == "" || in.UserID == 0 {
		writeErr(w, http.StatusBadRequest, "title and userId are required")
		return
	}

	// Находим существующие теги или создаём новые.
	var tags []models.Tag

	for _, name := range in.Tags {
		if name == "" {
			continue
		}

		tag := models.Tag{Name: name}

		if err := h.db.WithContext(r.Context()).
			FirstOrCreate(&tag, models.Tag{Name: name}).Error; err != nil {
			writeErr(w, http.StatusInternalServerError, "failed to create tag")
			return
		}

		tags = append(tags, tag)
	}

	// Создаём заметку и связываем её с тегами.
	note := models.Note{
		Title:   in.Title,
		Content: in.Content,
		UserID:  in.UserID,
		Tags:    tags,
	}

	if err := h.db.WithContext(r.Context()).Create(&note).Error; err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	// Загружаем автора и связанные теги.
	if err := h.db.WithContext(r.Context()).
		Preload("User").
		Preload("Tags").
		First(&note, note.ID).Error; err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to load note")
		return
	}

	writeJSON(w, http.StatusCreated, note)
}

// GetNoteByID возвращает заметку вместе с автором и тегами.
func (h *Handlers) GetNoteByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id == 0 {
		writeErr(w, http.StatusBadRequest, "bad id")
		return
	}

	var note models.Note

	err = h.db.WithContext(r.Context()).
		Preload("User").
		Preload("Tags").
		First(&note, id).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeErr(w, http.StatusNotFound, "note not found")
		return
	}

	if err != nil {
		writeErr(w, http.StatusInternalServerError, "database error")
		return
	}

	writeJSON(w, http.StatusOK, note)
}

// Единый формат JSON-ошибки.
type jsonErr struct {
	Error string `json:"error"`
}

// Отправка JSON-ответа.
func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)

	_ = json.NewEncoder(w).Encode(value)
}

// Отправка ошибки в формате JSON.
func writeErr(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, jsonErr{Error: message})
}
