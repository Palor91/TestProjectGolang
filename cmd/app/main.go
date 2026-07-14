package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"testProject/internal/adapter"
	"testProject/internal/cache"
	myhttp "testProject/internal/http"
	"testProject/internal/nats"
	"testProject/internal/nats/model"
	"testProject/internal/storage"
	"testProject/internal/workers"
)

func main() {
	ctx := context.Background()

	ordersCh := make(chan model.Order, 100)

	pg, err := storage.NewPostgres("localhost", "postgres", "postgres", "eventsdb", 5432)
	if err != nil {
		log.Fatal("postgres error:", err)
	}

	sub, err := nats.NewSubscriber("nats://localhost:4222", pg)
	if err != nil {
		log.Fatal("nats error:", err)
	}

	if err := sub.Subscribe(ctx, "orders", ordersCh); err != nil {
		log.Fatal("subscribe error:", err)
	}

	cash := cache.NewCache()

	storage := adapter.NewEventsService(pg, cash)

	go workers.WriterBD(ordersCh, storage)

	handlers := myhttp.NewHandlers(cash)

	rows, err := pg.DB.Query("SELECT table_name FROM information_schema.tables WHERE table_schema='public'")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("Список таблиц в базе:")
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			log.Fatal(err)
		}
		fmt.Println("-", name)
	}

	// _, err = pg.DB.Exec(`DROP TABLE IF EXISTS order_items, items, payments, deliveries, orders CASCADE;`)
	// if err != nil {
	// 	log.Fatal("Ошибка при удалении таблиц:", err)
	// }
	// fmt.Println("Все старые таблицы удалены")

	log.Println("test order published")
	log.Println("NATS subscriber started")

	http.HandleFunc("/order", handlers.GetEvent)
	http.HandleFunc("/orders", handlers.GetAllEvents)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}

	select {}
}
