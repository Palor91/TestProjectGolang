package adapter

import (
	"testProject/internal/cache"
	"testProject/internal/storage"
)

type PostgresAdapter struct {
	repo  *storage.PostgresStorage
	cache *cache.Cache
}

func NewEventsService(repo *storage.PostgresStorage, cache *cache.Cache) *PostgresAdapter {
	return &PostgresAdapter{repo: repo, cache: cache}
}
