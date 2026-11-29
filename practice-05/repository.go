package main

import (
	"context"
	"database/sql"
	"time"
)

// Task — модель задачи из таблицы PostgreSQL
type Task struct {
	ID        int
	Title     string
	Done      bool
	CreatedAt time.Time
}

// Repo — репозиторий для работы с базой данных
type Repo struct {
	DB *sql.DB
}

// NewRepo создаёт новый репозиторий
func NewRepo(db *sql.DB) *Repo {
	return &Repo{DB: db}
}

// CreateTask добавляет новую задачу в PostgreSQL
func (r *Repo) CreateTask(ctx context.Context, title string) (int, error) {
	var id int

	const query = `
		INSERT INTO tasks (title)
		VALUES ($1)
		RETURNING id;
	`

	err := r.DB.QueryRowContext(ctx, query, title).Scan(&id)

	return id, err
}

// ListTasks получает все задачи из PostgreSQL
func (r *Repo) ListTasks(ctx context.Context) ([]Task, error) {
	const query = `
		SELECT id, title, done, created_at
		FROM tasks
		ORDER BY id;
	`

	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task

	for rows.Next() {
		var task Task

		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Done,
			&task.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

// ListDone возвращает задачи с указанным статусом выполнения
func (r *Repo) ListDone(ctx context.Context, done bool) ([]Task, error) {
	const query = `
		SELECT id, title, done, created_at
		FROM tasks
		WHERE done = $1
		ORDER BY id;
	`

	rows, err := r.DB.QueryContext(ctx, query, done)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task

	for rows.Next() {
		var task Task

		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Done,
			&task.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

// FindByID возвращает задачу по её идентификатору
func (r *Repo) FindByID(ctx context.Context, id int) (*Task, error) {
	const query = `
		SELECT id, title, done, created_at
		FROM tasks
		WHERE id = $1;
	`

	var task Task

	err := r.DB.QueryRowContext(ctx, query, id).Scan(
		&task.ID,
		&task.Title,
		&task.Done,
		&task.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &task, nil
}

// CreateMany добавляет несколько задач в одной транзакции
func (r *Repo) CreateMany(ctx context.Context, titles []string) error {
	// Начинаем транзакцию
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	// Откатим транзакцию, если она не была успешно завершена
	defer tx.Rollback()

	const query = `
		INSERT INTO tasks (title)
		VALUES ($1);
	`

	// Добавляем каждую задачу
	for _, title := range titles {
		if _, err := tx.ExecContext(ctx, query, title); err != nil {
			return err
		}
	}

	// Подтверждаем изменения
	return tx.Commit()
}
