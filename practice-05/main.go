package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	// Загружаем настройки из .env
	if err := godotenv.Load(); err != nil {
		log.Println("Файл .env не найден, используем переменные окружения")
	}

	// Получаем строку подключения к PostgreSQL
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL не задан. Проверьте файл .env")
	}

	// Подключаемся к базе данных
	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("openDB error: %v", err)
	}
	defer db.Close()

	// Создаём репозиторий
	repo := NewRepo(db)

	// Добавляем три задачи в базу
	titles := []string{
		"Сделать ПЗ №5",
		"Купить кофе",
		"Проверить отчёты",
	}

	for _, title := range titles {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			3*time.Second,
		)

		id, err := repo.CreateTask(ctx, title)
		cancel()

		if err != nil {
			log.Fatalf("CreateTask error: %v", err)
		}

		log.Printf("Inserted task id=%d (%s)", id, title)
	}

	// Получаем список задач из PostgreSQL
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	tasks, err := repo.ListTasks(ctx)
	if err != nil {
		log.Fatalf("ListTasks error: %v", err)
	}

	// Выводим задачи в терминал
	fmt.Println("=== Tasks ===")

	for _, t := range tasks {
		fmt.Printf(
			"#%d | %-24s | done=%-5v | %s\n",
			t.ID,
			t.Title,
			t.Done,
			t.CreatedAt.Format(time.RFC3339),
		)
	}

	// Получаем только невыполненные задачи
	ctxDone, cancelDone := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancelDone()

	pendingTasks, err := repo.ListDone(ctxDone, false)
	if err != nil {
		log.Fatalf("ListDone error: %v", err)
	}

	fmt.Println("\n=== Pending Tasks (done=false) ===")

	for _, t := range pendingTasks {
		fmt.Printf(
			"#%d | %s | done=%v\n",
			t.ID,
			t.Title,
			t.Done,
		)
	}

	// Поиск задачи по ID
	ctxFind, cancelFind := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancelFind()

	taskID := 2

	foundTask, err := repo.FindByID(ctxFind, taskID)
	if err != nil {
		log.Printf("FindByID error for id=%d: %v", taskID, err)
	} else {
		fmt.Println("\n=== Find Task By ID ===")
		fmt.Printf("ID: %d\n", foundTask.ID)
		fmt.Printf("Title: %s\n", foundTask.Title)
		fmt.Printf("Done: %v\n", foundTask.Done)
		fmt.Printf("CreatedAt: %s\n",
			foundTask.CreatedAt.Format(time.RFC3339))
	}

	// Массовая вставка через транзакцию
	ctxMany, cancelMany := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancelMany()

	batchTitles := []string{
		"task 1",
		"task 2",
		"task 3",
	}

	if err := repo.CreateMany(ctxMany, batchTitles); err != nil {
		log.Fatalf("CreateMany error: %v", err)
	}

	fmt.Println("\n=== Transaction ===")
	fmt.Println("Successfully inserted 3 tasks")

	// Статистика пула соединений
	stats := db.Stats()

	fmt.Println("\n=== PostgreSQL Connection Pool ===")
	fmt.Printf("MaxOpenConnections: %d\n", stats.MaxOpenConnections)
	fmt.Printf("OpenConnections:    %d\n", stats.OpenConnections)
	fmt.Printf("InUse:              %d\n", stats.InUse)
	fmt.Printf("Idle:               %d\n", stats.Idle)
	fmt.Printf("WaitCount:          %d\n", stats.WaitCount)
	fmt.Printf("WaitDuration:       %s\n", stats.WaitDuration)
	fmt.Printf("MaxIdleClosed:      %d\n", stats.MaxIdleClosed)
	fmt.Printf("MaxLifetimeClosed:  %d\n", stats.MaxLifetimeClosed)
}
