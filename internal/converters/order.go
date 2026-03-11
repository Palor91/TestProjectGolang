package converters

import (
	nats "testProject/internal/nats/model"
	"testProject/internal/storage/model"
	"time"
)

func ConverterOrderNatsToSql(natsOrder *nats.Order) (*model.Order, error) {

	iItems := make([]model.Item, len(natsOrder.Items))
	for i := range natsOrder.Items {
		iItems[i] = *ConverterItemNatsToSql(&natsOrder.Items[i])
	}

	tTime, err := time.Parse("2006-01-02T15:04:05Z", natsOrder.DateCreated)
	if err != nil {
		return nil, err
	}

	return &model.Order{
		OrderUid:          natsOrder.OrderUid,
		TrackNumber:       natsOrder.TrackNumber,
		Entry:             natsOrder.Entry,
		Delivery:          *ConverterDeliveryNatsToSql(&natsOrder.Delivery),
		Payment:           *ConverterPaymentNatsToSql(&natsOrder.Payment),
		Items:             iItems,
		Locale:            natsOrder.Locale,
		InternalSignature: natsOrder.InternalSignature,
		CustomerId:        natsOrder.CustomerId,
		DeliveryService:   natsOrder.DeliveryService,
		Shardkey:          natsOrder.Shardkey,
		SmId:              natsOrder.SmId,
		DateCreated:       tTime,
		OofShard:          natsOrder.OofShard,
	}, nil
}
