package storage

import (
	"context"
	"testProject/internal/storage/model"
)

func (r *PostgresStorage) SaveOrder(ctx context.Context, e *model.Order) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	var orderID int

	err = tx.QueryRowContext(ctx,
		`INSERT INTO deliveries (name, phone, zip, city, address, region, email)
     VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		e.Delivery.Name, e.Delivery.Phone, e.Delivery.Zip, e.Delivery.City,
		e.Delivery.Address, e.Delivery.Region, e.Delivery.Email,
	).Scan(&e.DeliveryID)
	if err != nil {
		return err
	}

	err = tx.QueryRowContext(ctx,
		`INSERT INTO payments (transaction, request_id, currency, provider, amount, payment_dt, bank, delivery_cost, goods_total, custom_fee)
     VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
		e.Payment.Transaction, e.Payment.RequestId, e.Payment.Currency,
		e.Payment.Provider, e.Payment.Amount, e.Payment.PaymentDt,
		e.Payment.Bank, e.Payment.DeliveryCost, e.Payment.GoodsTotal,
		e.Payment.CustomFee,
	).Scan(&e.PaymentID)
	if err != nil {
		return err
	}

	err = tx.QueryRowContext(ctx,
		`INSERT INTO orders (order_uid, track_number, entry, delivery_id, payment_id,
     locale, internal_signature, customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard)
     VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) RETURNING id`,
		e.OrderUid, e.TrackNumber, e.Entry, e.DeliveryID, e.PaymentID,
		e.Locale, e.InternalSignature, e.CustomerId, e.DeliveryService, e.Shardkey, e.SmId,
		e.DateCreated, e.OofShard,
	).Scan(&orderID)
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
			item.Status, orderID,
		)
		if err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx,
			`INSERT INTO order_items (order_id, chrt_id, amount)
         VALUES ($1, $2, $3)`,
			orderID, item.ChrtID, item.Amount,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *PostgresStorage) GetOrderByUid(ctx context.Context, orderUid string) (*model.Order, error) {
	rows, err := r.DB.QueryContext(ctx, `
	SELECT 
	o.id, o.order_uid, o.track_number, o.entry, o.delivery_id, o.payment_id,
	o.locale, o.internal_signature, o.customer_id, o.delivery_service,
	o.shardkey, o.sm_id, o.date_created, o.oof_shard,
	
	d.name, d.phone, d.zip, d.city, d.address, d.region, d.email,
	
	p.transaction, p.request_id, p.currency, p.provider, p.amount,
	p.payment_dt, p.bank, p.delivery_cost, p.goods_total, p.custom_fee,

	i.chrt_id, i.track_number, i.price, i.rid, i.name, i.sale, i.size,
	i.total_price, i.nm_id, i.brand, i.status
	
	oi.order_id, oi.chrt_id, oi.amount

	FROM orders o
	JOIN delivery d ON o.delivery_id = d.id
	JOIN payment p ON o.payment_id = p.id
	JOIN items i ON o.id = i.order_id
	JOIN order_items oi ON o.order_uid = oi.order_id
	WHERE o.order_uid = $1
	`, orderUid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var order model.Order
	first := true

	for rows.Next() {
		var e model.Order
		var item model.Item
		var orderItem model.OrderItems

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
			&item.Status,

			&orderItem.OrderUid, &orderItem.ChrtID, &orderItem,
		); err != nil {
			return nil, err
		}
		if first {
			order = e
			first = false
		}
		order.Items = append(order.Items, item)
		order.OrderItems = append(order.OrderItems, orderItem)
	}

	return &order, nil
}

func (r *PostgresStorage) GetAllEvents(ctx context.Context) ([]model.Order, error) {
	ordersMap := make(map[string]*model.Order)
	rows, err := r.DB.QueryContext(ctx, `
	SELECT 
	o.id, o.order_uid, o.track_number, o.entry, o.delivery_id, o.payment_id,
	o.locale, o.internal_signature, o.customer_id, o.delivery_service,
	o.shardkey, o.sm_id, o.date_created, o.oof_shard,
	
	d.name, d.phone, d.zip, d.city, d.address, d.region, d.email,
	
	p.transaction, p.request_id, p.currency, p.provider, p.amount,
	p.payment_dt, p.bank, p.delivery_cost, p.goods_total, p.custom_fee,

	i.chrt_id, i.track_number, i.price, i.rid, i.name, i.sale, i.size,
	i.total_price, i.nm_id, i.brand, i.status,

	oi.order_id, oi.chrt_id, oi.amount
	
	FROM orders o
	JOIN delivery d ON o.delivery_id = d.id
	JOIN payment p ON o.payment_id = p.id
	JOIN items i ON o.id = i.order_id
	JOIN order_items oi ON o.order_uid = oi.order_id;
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]model.Order, 0, len(ordersMap))

	var order model.Order
	var item model.Item
	var orderItem model.OrderItems

	for rows.Next() {

		if err := rows.Scan(&order.ID, &order.OrderUid, &order.TrackNumber, &order.Entry, &order.DeliveryID, &order.PaymentID,
			&order.Locale, &order.InternalSignature, &order.CustomerId, &order.DeliveryService,
			&order.Shardkey, &order.SmId, &order.DateCreated, &order.OofShard,

			&order.Delivery.Name, &order.Delivery.Phone, &order.Delivery.Zip, &order.Delivery.City,
			&order.Delivery.Address, &order.Delivery.Region, &order.Delivery.Email,

			&order.Payment.Transaction, &order.Payment.RequestId, &order.Payment.Currency,
			&order.Payment.Provider, &order.Payment.Amount, order.Payment.PaymentDt,
			&order.Payment.Bank, &order.Payment.DeliveryCost, &order.Payment.GoodsTotal,
			&order.Payment.CustomFee,

			&item.ChrtID, &item.TrackNumber, &item.Price, &item.Rid,
			&item.Name, &item.Sale, &item.Size,
			&item.TotalPrice, &item.NmId, &item.Brand,
			&item.Status,

			&orderItem.OrderUid, &orderItem.ChrtID, &orderItem.Amount); err != nil {
			return nil, err
		}
		if existing, ok := ordersMap[order.OrderUid]; ok {
			existing.Items = append(existing.Items, item)
			existing.OrderItems = append(existing.OrderItems, orderItem)
		} else {
			order.Items = []model.Item{item}
			order.OrderItems = []model.OrderItems{orderItem}
			ordersMap[order.OrderUid] = &order
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}

		for _, o := range ordersMap {
			orders = append(orders, *o)
		}
	}
	return orders, nil
}
