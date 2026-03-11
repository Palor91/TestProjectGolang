package nats

import (
	"context"
	"encoding/json"
	"log"

	"testProject/internal/nats/model"
	"testProject/internal/storage"

	"github.com/nats-io/nats.go"
)

type Subscriber struct {
	nc      *nats.Conn
	service *storage.EventsService
}

func NewSubscriber(url string, service *storage.EventsService) (*Subscriber, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}

	return &Subscriber{
		nc:      nc,
		service: service,
	}, nil
}

func (s *Subscriber) Subscribe(ctx context.Context, subject string) error {
	_, err := s.nc.Subscribe(subject, func(msg *nats.Msg) {
		var event model.Order

		if err := json.Unmarshal(msg.Data, &event); err != nil {
			log.Println("failed to unmarshal event:", err)
			return
		}

		if err := s.service.AddEvent(ctx, event); err != nil {
			log.Println("failed to save event:", err)
			return
		}

		log.Println("event saved:", event.OrderUid)
	})

	return err
}
