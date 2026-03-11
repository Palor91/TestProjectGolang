package storage

import (
	"context"
	"testProject/internal/cache"
	"testProject/internal/storage/model"
)

type EventsService struct {
	repo  *EventsRepo
	cache *cache.Cache
}

func NewEventsService(repo *EventsRepo, cache *cache.Cache) *EventsService {
	return &EventsService{repo: repo, cache: cache}
}

func (s *EventsService) AddEvent(ctx context.Context, e *model.Order) error {
	// 1. Сохраняем в базу
	if err := s.repo.SaveEvent(ctx, e); err != nil {
		return err
	}

	// 2. Кладём в кеш
	s.cache.Set(e)

	return nil
}
