package adapter

import (
	"context"
	"log"
	"testProject/internal/converters"
	"testProject/internal/nats/model"
)

func (s *PostgresAdapter) SaveOrder(ctx context.Context, e *model.Order) error {
	ordersql, err := converters.ConverterOrderNatsToSql(e)
	if err != nil {
		return err
	}

	if err := s.repo.SaveOrder(ctx, ordersql); err != nil {
		return err
	}

	s.cache.Set(ordersql)
	log.Printf("Order %s saved to DB and cache", ordersql.OrderUid)

	return nil
}
