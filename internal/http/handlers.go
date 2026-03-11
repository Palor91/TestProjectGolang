package http

import (
	"encoding/json"
	"net/http"

	"testProject/internal/cache"
)

type Handlers struct {
	cache *cache.Cache
}

func NewHandlers(c *cache.Cache) *Handlers {
	return &Handlers{cache: c}
}

func (h *Handlers) GetEvent(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")

	event, ok := h.cache.Get(idStr)
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(event)
}

func (h *Handlers) GetAllEvents(w http.ResponseWriter, r *http.Request) {
	events := h.cache.GetAll()
	json.NewEncoder(w).Encode(events)
}
