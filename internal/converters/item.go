package converters

import (
	nats "testProject/internal/nats/model"
	"testProject/internal/storage/model"
)

func ConverterItemNatsToSql(natsItem *nats.Item) *model.Item {
	return &model.Item{
		ChrtID:      natsItem.ChrtID,
		TrackNumber: natsItem.TrackNumber,
		Price:       natsItem.Price,
		Rid:         natsItem.Rid,
		Name:        natsItem.Name,
		Sale:        natsItem.Sale,
		Size:        natsItem.Size,
		TotalPrice:  natsItem.TotalPrice,
		NmId:        natsItem.NmId,
		Brand:       natsItem.Brand,
	}
}
