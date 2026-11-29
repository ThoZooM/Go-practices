package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/ThoZooM/Go-practices/practice-07/internal/cache"
)

func main() {
	// Создаём клиент Redis
	c := cache.New("localhost:6379")

	// Создаём HTTP-роутер
	mux := http.NewServeMux()

	// SET — сохранение значения с TTL 10 секунд
	mux.HandleFunc("/set", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		value := r.URL.Query().Get("value")

		if key == "" || value == "" {
			http.Error(w, "key and value required", http.StatusBadRequest)
			return
		}

		err := c.Set(key, value, 10*time.Second)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		fmt.Fprintf(w, "OK: %s=%s (TTL 10s)", key, value)
	})

	// GET — получение значения из Redis
	mux.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")

		if key == "" {
			http.Error(w, "key required", http.StatusBadRequest)
			return
		}

		value, err := c.Get(key)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		fmt.Fprintf(w, "VALUE: %s=%s", key, value)
	})

	// TTL — получение оставшегося времени жизни ключа
	mux.HandleFunc("/ttl", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")

		if key == "" {
			http.Error(w, "key required", http.StatusBadRequest)
			return
		}

		ttl, err := c.TTL(key)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		fmt.Fprintf(w, "TTL for %s: %v", key, ttl)
	})

	// Запуск сервера
	log.Println("Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
