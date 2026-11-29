package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache — клиент для работы с Redis
type Cache struct {
	rdb *redis.Client
}

// New создаёт подключение к Redis
func New(addr string) *Cache {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "",
		DB:       0,
	})

	return &Cache{rdb: rdb}
}

// Set сохраняет значение в Redis с указанным TTL
func (c *Cache) Set(key string, value string, ttl time.Duration) error {
	return c.rdb.Set(
		context.Background(),
		key,
		value,
		ttl,
	).Err()
}

// Get получает значение из Redis по ключу
func (c *Cache) Get(key string) (string, error) {
	return c.rdb.Get(
		context.Background(),
		key,
	).Result()
}

// TTL возвращает оставшееся время жизни ключа
func (c *Cache) TTL(key string) (time.Duration, error) {
	return c.rdb.TTL(
		context.Background(),
		key,
	).Result()
}
