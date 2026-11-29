package db

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDeps хранит клиент и базу данных MongoDB.
type MongoDeps struct {
	Client   *mongo.Client
	Database *mongo.Database
}

// ConnectMongo создаёт подключение и проверяет доступность MongoDB.
func ConnectMongo(ctx context.Context, uri, dbName string) (*MongoDeps, error) {
	opts := options.Client().ApplyURI(uri)

	cli, err := mongo.NewClient(opts)
	if err != nil {
		return nil, err
	}

	// Ограничиваем время подключения 10 секундами.
	dialCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := cli.Connect(dialCtx); err != nil {
		return nil, err
	}

	// Проверяем, что сервер MongoDB отвечает.
	pingCtx, cancelPing := context.WithTimeout(ctx, 3*time.Second)
	defer cancelPing()

	if err := cli.Ping(pingCtx, nil); err != nil {
		_ = cli.Disconnect(context.Background())
		return nil, err
	}

	return &MongoDeps{
		Client:   cli,
		Database: cli.Database(dbName),
	}, nil
}
