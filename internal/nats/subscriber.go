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
	service *storage.PostgresStorage
}

func NewSubscriber(url string, service *storage.PostgresStorage) (*Subscriber, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}

	return &Subscriber{
		nc:      nc,
		service: service,
	}, nil
}

func (s *Subscriber) Subscribe(ctx context.Context, subject string, ch chan<- model.Order) error {
	_, err := s.nc.Subscribe(subject, func(msg *nats.Msg) {
		log.Printf("got msg from NATS: %s", string(msg.Data))

		var event model.Order

		if err := json.Unmarshal(msg.Data, &event); err != nil {
			log.Println("failed to unmarshal event:", err)
			return
		}

		select {
		case ch <- event:
			log.Println("Event sent to channel:", event.OrderUid)

		case <-ctx.Done():
			log.Println("Context canceled, stop sending")
			return
		}
	})
	return err
}
