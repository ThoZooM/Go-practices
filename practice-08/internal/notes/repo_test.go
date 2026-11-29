package notes_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/ThoZooM/Go-practices/practice-08/internal/db"
	"github.com/ThoZooM/Go-practices/practice-08/internal/notes"
)

func TestNotesCRUD(t *testing.T) {
	// Загружаем настройки из .env в корне практики.
	_ = godotenv.Load("../../.env")

	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Fatal("MONGO_URI is not configured")
	}

	// Создаём уникальную базу для теста.
	dbName := "pz8_test_" + primitive.NewObjectID().Hex()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	deps, err := db.ConnectMongo(ctx, uri, dbName)
	if err != nil {
		t.Fatalf("MongoDB connection failed: %v", err)
	}

	// После теста удаляем временную базу.
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cleanupCancel()

		if err := deps.Database.Drop(cleanupCtx); err != nil {
			t.Errorf("drop test database: %v", err)
		}
		if err := deps.Client.Disconnect(cleanupCtx); err != nil {
			t.Errorf("disconnect MongoDB: %v", err)
		}
	})

	repo, err := notes.NewRepo(deps.Database)
	if err != nil {
		t.Fatalf("create repository: %v", err)
	}

	// 1. CREATE
	created, err := repo.Create(ctx, "Test note", "Original content")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if created.ID.IsZero() {
		t.Fatal("Create returned empty ObjectID")
	}

	// 2. READ BY ID
	got, err := repo.ByID(ctx, created.ID.Hex())
	if err != nil {
		t.Fatalf("ByID failed: %v", err)
	}

	if got.Title != "Test note" {
		t.Fatalf("expected Test note, got %q", got.Title)
	}

	// 3. LIST
	items, err := repo.List(ctx, "Test", 10, 0)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 note, got %d", len(items))
	}

	// 4. UPDATE
	newContent := "Updated content"

	updated, err := repo.Update(
		ctx,
		created.ID.Hex(),
		nil,
		&newContent,
	)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	if updated.Content != newContent {
		t.Fatalf(
			"expected %q, got %q",
			newContent,
			updated.Content,
		)
	}

	// 5. DELETE
	err = repo.Delete(ctx, created.ID.Hex())
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// 6. Проверяем, что заметка удалена.
	_, err = repo.ByID(ctx, created.ID.Hex())
	if err != notes.ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
