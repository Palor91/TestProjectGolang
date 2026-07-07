package model

type OrderItems struct {
	OrderUid   string       `db:"order_id"`
	ChrtID     int64        `db:"chrt_id"`
	Amount     int64        `db:"amount"`
	OrderItems []OrderItems `json:"order_items"`
}
