# Go High-Load Microservice

Микросервис на Go 1.22+ с:

- REST API для управления пользователями (`/api/users`)
- Конкурентной обработкой (goroutines для логирования, уведомлений, ошибок)
- Rate limiting (`golang.org/x/time/rate`)
- Метриками Prometheus (`/metrics`)
- Контейнеризацией (Docker + docker-compose)
- Примерной интеграцией с MinIO (S3-совместимое хранилище)

## Запуск локально

```bash
go mod tidy
go run main.go
```

Сервис будет слушать `http://localhost:8080`.

## Запуск в Docker / docker-compose

```bash
docker-compose up --build
```

После старта:

- API: http://localhost:8080/api/users
- Метрики: http://localhost:8080/metrics
- Health: http://localhost:8080/health
- MinIO S3 endpoint: http://localhost:9000
- MinIO console: http://localhost:9001 (логин/пароль: `minioadmin` / `minioadmin`)

## Примеры запросов

### Создание пользователя

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com"}'
```

### Получение всех пользователей

```bash
curl http://localhost:8080/api/users
```

### Обновление пользователя

```bash
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","email":"alice2@example.com"}'
```

### Удаление пользователя

```bash
curl -X DELETE http://localhost:8080/api/users/1
```

## Нагрузочное тестирование (wrk)

Пример команды:

```bash
wrk -t12 -c500 -d60s http://localhost:8080/api/users
```

Ожидаемые показатели (целевые):

- RPS: > 1000
- Средняя latency: < 10 ms
- Ошибки: 0

Скриншоты результата `wrk` и анализ добавьте в отчёт `.docx`.

## Интеграция с MinIO

Переменные окружения:

- `MINIO_ENDPOINT` (по умолчанию `minio:9000` в compose)
- `MINIO_ACCESS_KEY` (`minioadmin`)
- `MINIO_SECRET_KEY` (`minioadmin`)
- `MINIO_BUCKET` (по умолчанию `logs`)

При старте сервис создаёт bucket (если его нет) и выполняет health-check через `/health`.

В `services/integration_service.go` можно реализовать:

- Запись audit-логов в S3
- Хранение бэкапов/отчётов
- Хранение экспортов данных пользователей и т.п.

## Что добавить в отчёт (.docx)

1. **Скриншоты `wrk`** при нагрузке (как минимум 1 прогон).
2. **Описание реализации интеграции с MinIO**:
   - Как формируется клиент
   - Как и что пишется / читается из бакета
   - Поток данных.
3. **Сравнение Go vs Java в high-load (≥ 500 слов)**:
   - Модель конкурентности (goroutines + channels vs threads / virtual threads)
   - Память и GC
   - Типовые стеки (Go net/http vs Spring/Netty)
   - Простота деплоя (single binary vs JVM).
4. **Анализ альтернатив (Quarkus, Rust)**:
   - Кратко об архитектуре
   - Плюсы/минусы под high-load
   - Примеры сценариев, где они предпочтительнее / хуже Go.
