package main

import (
	"context"
	"log"

	"testProject/internal/nats"
	"testProject/internal/nats/model"
	"testProject/internal/storage"
)

func main() {
	ctx := context.Background()

	ordersCh := make(chan model.Order, 100)

	// 1. Подключаемся к Postgres
	pg, err := storage.NewPostgres("localhost", "postgres", "postgres", "eventsdb", 5432)
	if err != nil {
		log.Fatal("postgres error:", err)
	}

	// 6. NATS subscriber
	sub, err := nats.NewSubscriber("nats://localhost:4222", pg)
	if err != nil {
		log.Fatal("nats error:", err)
	}

	if err := sub.Subscribe(ctx, "events", ordersCh); err != nil {
		log.Fatal("subscribe error:", err)
	}

	log.Println("test order published")

	log.Println("NATS subscriber started")

	// 8. Блокируем main, чтобы сервис не завершился
	select {}
}
