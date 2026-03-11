package storage

import (
	"context"
	"database/sql"
	"testProject/internal/storage/model"
)

type EventsRepo struct {
	db *sql.DB
}

func NewEventsRepo(pg *Postgres) *EventsRepo {
	return &EventsRepo{db: pg.DB}
}

func (r *EventsRepo) SaveEvent(ctx context.Context, e *model.Order) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	err = tx.QueryRowContext(ctx,
		`INSERT INTO delivery (name, phone, zip, city, address, region, email)
		VALUES ($1, $2, $3, $4, $5, $6, $7) returning id`,
		e.Delivery.Name, e.Delivery.Phone, e.Delivery.Zip, e.Delivery.City,
		e.Delivery.Address, e.Delivery.Region, e.Delivery.Email,
	).Scan(&e.Delivery.ID)
	if err != nil {
		return err
	}

	err = tx.QueryRowContext(ctx,
		`INSERT INTO payment (transaction, request_id, currency, provider, amount, payment_dt, bank, delivery_cost, goods_total, custom_fee)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) returning id`,
		e.Payment.Transaction, e.Payment.RequestId, e.Payment.Currency,
		e.Payment.Provider, e.Payment.Amount, e.Payment.PaymentDt,
		e.Payment.Bank, e.Payment.DeliveryCost, e.Payment.GoodsTotal,
		e.Payment.CustomFee,
	).Scan(&e.Payment.ID)
	if err != nil {
		return err
	}

	err = tx.QueryRowContext(ctx,
		`INSERT INTO orders (order_uid, track_number, entry, delivery_id, payment_id,
		locale, internal_signature, customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) returning id`,
		e.OrderUid, e.TrackNumber, e.Entry, e.DeliveryID, e.PaymentID,
		e.Locale, e.InternalSignature, e.CustomerId, e.DeliveryService, e.Shardkey, e.SmId,
		e.DateCreated, e.OofShard,
	).Scan(&e.ID)
	if err != nil {
		return err
	}

	for _, item := range e.Items {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO items (chrt_id, track_number, price, rid, name, sale, size,
			total_price, nm_id, brand, status, order_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
			item.ChrtID, item.TrackNumber, item.Price, item.Rid,
			item.Name, item.Sale, item.Size,
			item.TotalPrice, item.NmId, item.Brand,
			item.Status, e.ID,
		)
		if err != nil {
			return err
		}
	}

	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}

func (r *EventsRepo) GetOrderByUid(ctx context.Context, orderUid string) (*model.Order, error) {
	rows, err := r.db.QueryContext(ctx, `
	SELECT 
	o.id, o.order_uid, o.track_number, o.entry, o.delivery_id, o.payment_id,
	o.locale, o.internal_signature, o.customer_id, o.delivery_service,
	o.shardkey, o.sm_id, o.date_created, o.oof_shard,
	
	d.name, d.phone, d.zip, d.city, d.address, d.region, d.email,
	
	p.transaction, p.request_id, p.currency, p.provider, p.amount,
	p.payment_dt, p.bank, p.delivery_cost, p.goods_total, p.custom_fee,

	i.chrt_id, i.track_number, i.price, i.rid, i.name, i.sale, i.size,
	i.total_price, i.nm_id, i.brand, i.status
	
	FROM orders o
	JOIN delivery d ON o.delivery_id = d.id
	JOIN payment p ON o.payment_id = p.id
	JOIN items i ON o.id = i.order_id
	WHERE o.order_uid = $1
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var order model.Order
	first := true

	for rows.Next() {
		var e model.Order
		var item model.Item
		if err := rows.Scan(&e.ID, &e.OrderUid, &e.TrackNumber, &e.Entry, &e.DeliveryID, &e.PaymentID,
			&e.Locale, &e.InternalSignature, &e.CustomerId, &e.DeliveryService,
			&e.Shardkey, &e.SmId, &e.DateCreated, &e.OofShard,

			&e.Delivery.Name, &e.Delivery.Phone, &e.Delivery.Zip, &e.Delivery.City,
			&e.Delivery.Address, &e.Delivery.Region, &e.Delivery.Email,

			&e.Payment.Transaction, &e.Payment.RequestId, &e.Payment.Currency,
			&e.Payment.Provider, &e.Payment.Amount, e.Payment.PaymentDt,
			&e.Payment.Bank, &e.Payment.DeliveryCost, &e.Payment.GoodsTotal,
			&e.Payment.CustomFee,

			&item.ChrtID, &item.TrackNumber, &item.Price, &item.Rid,
			&item.Name, &item.Sale, &item.Size,
			&item.TotalPrice, &item.NmId, &item.Brand,
			&item.Status); err != nil {
			return nil, err
		}
		if first {
			order = e
			first = false
		}
		order.Items = append(order.Items, item)
	}

	return &order, nil
}
