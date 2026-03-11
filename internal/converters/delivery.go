package converters

import (
	nats "testProject/internal/nats/model"
	"testProject/internal/storage/model"
)

func ConverterDeliveryNatsToSql(natsDelivery *nats.Delivery) *model.Delivery {
	return &model.Delivery{
		Name:    natsDelivery.Name,
		Phone:   natsDelivery.Phone,
		Zip:     natsDelivery.Zip,
		City:    natsDelivery.City,
		Address: natsDelivery.Address,
		Region:  natsDelivery.Region,
		Email:   natsDelivery.Email,
	}
}
