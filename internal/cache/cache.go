package cache

import (
	"sync"
	"testProject/internal/storage/model"
)

type Cache struct {
	mu     sync.RWMutex
	events map[string]*model.Order
}

func NewCache() *Cache {
	return &Cache{
		events: make(map[string]*model.Order),
	}
}
func (c *Cache) Set(e *model.Order) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.events[e.OrderUid] = e
}

func (c *Cache) Get(id string) (*model.Order, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.events[id]
	return e, ok
}

func (c *Cache) LoadFromDB(events []*model.Order) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, e := range events {
		c.events[e.OrderUid] = e
	}
}

func (c *Cache) GetAll() []*model.Order {
	c.mu.RLock()
	defer c.mu.RUnlock()

	events := make([]*model.Order, 0, len(c.events))
	for _, e := range c.events {
		events = append(events, e)
	}
	return events
}
