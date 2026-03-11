package main

import (
	"context"
	"log"

	"testProject/internal/cache"
	"testProject/internal/http"
	"testProject/internal/nats"
	"testProject/internal/storage"
)

func main() {
	ctx := context.Background()

	// 1. Подключаемся к Postgres
	pg, err := storage.NewPostgres("localhost", "postgres", "postgres", "eventsdb", 5432)
	if err != nil {
		log.Fatal("postgres error:", err)
	}

	// 2. Создаём репозиторий
	repo := storage.NewEventsRepo(pg)

	// 3. Создаём кеш
	c := cache.NewCache()

	// 4. Загружаем данные из базы
	events, err := repo.GetAllEvents(ctx)
	if err != nil {
		log.Fatal("failed to load events:", err)
	}

	c.LoadFromDB(events)

	log.Printf("cache initialized, loaded %d events\n", len(events))

	// 5. EventsService
	service := storage.NewEventsService(repo, c)

	// 6. NATS subscriber
	sub, err := nats.NewSubscriber("nats://localhost:4222", service)
	if err != nil {
		log.Fatal("nats error:", err)
	}

	if err := sub.Subscribe(ctx, "events"); err != nil {
		log.Fatal("subscribe error:", err)
	}

	log.Println("NATS subscriber started")

	// 7. HTTP server
	handlers := http.NewHandlers(c)
	server := http.NewServer()

	server.Handle("/events", handlers.GetAllEvents)
	server.Handle("/event", handlers.GetEvent)

	go func() {
		if err := server.Start(":8080"); err != nil {
			log.Fatal(err)
		}
	}()

	// 8. Блокируем main, чтобы сервис не завершился
	select {}
}
