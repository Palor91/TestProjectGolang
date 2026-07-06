package workers

import (
	"context"
	"log"
	"testProject/internal/nats/model"
)

func writerBD(ch <-chan model.Order, storage interface {
	SaveOrder(context.Context, *model.Order) error
}) {
	ctx := context.Background()

	for order := range ch {
		if err := storage.SaveOrder(ctx, &order); err != nil {
			log.Printf("failed to save order %s: %v", order.OrderUid, err)
			continue
		}
		log.Printf("order %s saved", order.OrderUid)
	}
}
