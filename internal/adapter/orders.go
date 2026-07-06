package adapter

import (
	"context"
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

	// 2. Кладём в кеш
	s.cache.Set(ordersql)

	return nil
}
