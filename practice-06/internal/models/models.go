package models

import "time"

// User — пользователь, который создаёт заметки
type User struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"size:100;not null"`
	Email string `gorm:"size:200;uniqueIndex;not null"`
	Notes []Note // Связь 1:N

	CreatedAt time.Time
	UpdatedAt time.Time
}

// Note — заметка, принадлежащая пользователю
type Note struct {
	ID      uint   `gorm:"primaryKey"`
	Title   string `gorm:"size:200;not null"`
	Content string `gorm:"type:text"`

	UserID uint `gorm:"not null"`
	User   User

	// Связь M:N через таблицу note_tags
	Tags []Tag `gorm:"many2many:note_tags;"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

// Tag — тег для классификации заметок
type Tag struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"size:50;uniqueIndex;not null"`

	// Обратная связь M:N
	Notes []Note `gorm:"many2many:note_tags;"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
