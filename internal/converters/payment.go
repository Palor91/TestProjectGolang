package converters

import (
	nats "testProject/internal/nats/model"
	"testProject/internal/storage/model"
)

func ConverterPaymentNatsToSql(natsPayment *nats.Payment) *model.Payment {
	return &model.Payment{
		Transaction:  natsPayment.Transaction,
		RequestId:    natsPayment.RequestId,
		Currency:     natsPayment.Currency,
		Provider:     natsPayment.Provider,
		Amount:       natsPayment.Amount,
		PaymentDt:    natsPayment.PaymentDt,
		Bank:         natsPayment.Bank,
		DeliveryCost: natsPayment.DeliveryCost,
		GoodsTotal:   natsPayment.GoodsTotal,
		CustomFee:    natsPayment.CustomFee,
	}
}
