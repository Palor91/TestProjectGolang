package model

import "time"

type Order struct {
	ID                int          `db:"id"`
	OrderUid          string       `db:"order_uid"`
	TrackNumber       string       `db:"track_number"`
	Entry             string       `db:"entry"`
	DeliveryID        int          `db:"delivery_id"`
	Delivery          Delivery     `db:"-"`
	PaymentID         int          `db:"payment_id"`
	Payment           Payment      `db:"-"`
	Locale            string       `db:"locale"`
	InternalSignature string       `db:"internal_signature"`
	CustomerId        string       `db:"customer_id"`
	DeliveryService   string       `db:"delivery_service"`
	Shardkey          string       `db:"shardkey"`
	SmId              int          `db:"sm_id"`
	DateCreated       time.Time    `db:"date_created"`
	OofShard          string       `db:"oof_shard"`
	Items             []Item       `db:"-"`
	OrderItems        []OrderItems `db:"order_items"`
}
