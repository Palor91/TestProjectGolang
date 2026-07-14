package storage

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

type PostgresStorage struct {
	DB *sql.DB
}

func NewPostgres(host, user, password, dbname string, port int) (*PostgresStorage, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=disable",
		host, user, password, dbname, port,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	stmts := []string{
		`CREATE TABLE IF NOT EXISTS deliveries (
            id SERIAL PRIMARY KEY,
            name TEXT,
            phone TEXT,
            zip TEXT,
            city TEXT,
            address TEXT,
            region TEXT,
            email TEXT
        )`,

		`CREATE TABLE IF NOT EXISTS payments (
            id SERIAL PRIMARY KEY,
            transaction TEXT,
            request_id TEXT,
            currency TEXT,
            provider TEXT,
            amount INT,
            payment_dt BIGINT,
            bank TEXT,
            delivery_cost INT,
            goods_total INT,
            custom_fee INT
        )`,

		`CREATE TABLE IF NOT EXISTS orders (
            id SERIAL PRIMARY KEY,
            order_uid TEXT UNIQUE NOT NULL,
            track_number TEXT,
            entry TEXT,
            locale TEXT,
            internal_signature TEXT,
            customer_id TEXT,
            delivery_service TEXT,
            shardkey TEXT,
            sm_id INT,
            date_created TIMESTAMP,
            oof_shard TEXT,
            delivery_id INT REFERENCES deliveries(id) ON DELETE CASCADE,
            payment_id INT REFERENCES payments(id) ON DELETE CASCADE
        )`,

		`CREATE TABLE IF NOT EXISTS items (
            id SERIAL PRIMARY KEY,
            chrt_id BIGINT UNIQUE NOT NULL,
            track_number TEXT,
            price INT,
            rid TEXT,
            name TEXT,
            sale INT,
            size TEXT,
            total_price INT,
            nm_id BIGINT,
            brand TEXT,
            status INT,
            order_id INT REFERENCES orders(id) ON DELETE CASCADE
        )`,

		`CREATE TABLE IF NOT EXISTS order_items (
            id SERIAL PRIMARY KEY,
            order_id INT REFERENCES orders(id) ON DELETE CASCADE,
            chrt_id BIGINT REFERENCES items(chrt_id) ON DELETE CASCADE,
            amount INT NOT NULL,
            UNIQUE (order_id, chrt_id)
        )`,
	}

	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return nil, fmt.Errorf("ошибка создания таблицы: %w", err)
		}
	}

	return &PostgresStorage{DB: db}, nil
}
