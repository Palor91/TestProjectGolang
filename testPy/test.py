import asyncio
import json
from nats.aio.client import Client as NATS

async def main():
    nc = NATS()
    await nc.connect("nats://localhost:4222")

    order = {
        "order_uid": "py-test-001",
        "track_number": "TRACK-PY-001",
        "entry": "web",
        "delivery": {
            "name": "Ivan",
            "phone": "123456",
            "zip": "12345",
            "city": "Moscow",
            "address": "Red Square 1",
            "region": "Moscow",
            "email": "ivan@example.com"
        },
        "payment": {
            "transaction": "tx-001",
            "request_id": "req-001",
            "currency": "RUB",
            "provider": "Sberbank",
            "amount": 500,
            "payment_dt": 1720272000,
            "bank": "Sber",
            "delivery_cost": 50,
            "goods_total": 450,
            "custom_fee": 0
        },
        "items": [
            {
                "chrt_id": 1,
                "track_number": "TRACK-PY-001",
                "price": 100,
                "rid": "RID-001",
                "name": "T-shirt",
                "sale": 10,
                "size": "M",
                "total_price": 90,
                "nm_id": 123456,
                "brand": "Nike",
                "status": 1
            }
        ],
        "locale": "ru",
        "internal_signature": "sig-001",
        "customer_id": "cust-001",
        "delivery_service": "DHL",
        "shardkey": "1",
        "sm_id": 1,
        "date_created": "2026-07-06T10:00:00Z",
        "oof_shard": "1"
    }

    # сериализация в JSON
    data = json.dumps(order).encode()

    # публикация в NATS
    await nc.publish("orders", data)
    await nc.flush()

    print("Сообщение отправлено в NATS")

    await nc.close()

if __name__ == "__main__":
    asyncio.run(main())
