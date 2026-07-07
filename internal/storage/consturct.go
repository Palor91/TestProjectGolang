package storage

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

type PostgresStorage struct {
	db *sql.DB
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

	db.Exec(`CREATE TABLE IF NOT EXISTS orders (
            order_id TEXT PRIMARY KEY,
            track_number TEXT,
            entry TEXT,
            locale TEXT,
            internal_signature TEXT,
            customer_id TEXT,
            delivery_service TEXT,
            shardkey TEXT,
            sm_id INT,
            date_created TIMESTAMP,
            oof_shard TEXT
        )`,

		`CREATE TABLE IF NOT EXISTS deliveries (
            order_id TEXT REFERENCES orders(order_id) ON DELETE CASCADE,
            name TEXT,
            phone TEXT,
            zip TEXT,
            city TEXT,
            address TEXT,
            region TEXT,
            email TEXT
        )`,

		`CREATE TABLE IF NOT EXISTS payments (
            order_id TEXT REFERENCES orders(order_id) ON DELETE CASCADE,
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

		`CREATE TABLE IF NOT EXISTS items (
            chrt_id BIGINT,
            track_number TEXT,
            price INT,
            rid TEXT,
            name TEXT,
            sale INT,
            size TEXT,
            total_price INT,
            nm_id BIGINT,
            brand TEXT,
            status INT
        );
		CREATE TABLE order_items (
    		order_id TEXT REFERENCES orders(order_id) ON DELETE CASCADE,
    		chrt_id BIGINT REFERENCES items(chrt_id) ON DELETE CASCADE,
			amount INT not null
    		PRIMARY KEY (order_id, chrt_id)
	);`)
	return &PostgresStorage{db: db}, nil
}
