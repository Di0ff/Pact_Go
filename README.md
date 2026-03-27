# Pact Go

Telegram gRPC сервис на базе gotd

## Запуск

```bash
cp .env.example .env

go run ./cmd/...
```

## API
Методы:
- `CreateSession` - создаёт сессию, возвращает QR для авторизации
- `DeleteSession` - удаляет сессию
- `SendMessage` - отправка сообщения
- `SubscribeMessages` - подписка на входящие

## Структура

```
cmd/           точка входа
api/           grpc хендлеры  
internal/      бизнес логика (client, session, store, config)
pkg/           переиспользуемое (errors, logger)
proto/         protobuf схема
gen/           сгенерированный код
```

## Тесты

```bash
go test ./...
```

## gRPC

```bash
# список методов
grpcurl -plaintext localhost:8080 list

# создать сессию
grpcurl -plaintext localhost:8080 pact.telegram.TelegramService/CreateSession

# создать сессию и открыть QR
grpcurl -plaintext localhost:8080 pact.telegram.TelegramService/CreateSession | jq -r '.qrCode' | base64 -d > qr.png && open qr.png

# удалить сессию
grpcurl -plaintext -d '{"session_id": ""}' localhost:8080 pact.telegram.TelegramService/DeleteSession

# отправить сообщение
grpcurl -plaintext -d '{"session_id": "", "peer": "@", "text": "kim"}' localhost:8080 pact.telegram.TelegramService/SendMessage

# подписка на сообщения
grpcurl -plaintext -d '{"session_id": ""}' localhost:8080 pact.telegram.TelegramService/SubscribeMessages
```