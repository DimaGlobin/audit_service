# Audit Service

Сервис аудита для сбора и хранения событий в распределенной системе.

## Архитектура

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              ЗАПИСЬ СОБЫТИЙ                                 │
│                                                                             │
│   ┌──────────┐        ┌─────────┐        ┌──────────────────────────────┐  │
│   │ Producer │───────▶│  Kafka  │───────▶│  Audit Service (Consumer)    │  │
│   │ (mock)   │        │         │        │  - app-1                     │  │
│   └──────────┘        └─────────┘        │  - app-2                     │  │
│                                          │  (consumer group)            │  │
│                                          └──────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────────────┐
│                              ЧТЕНИЕ СОБЫТИЙ                                 │
│                                                                             │
│   ┌─────────┐        ┌─────────────┐        ┌────────────────────────────┐ │
│   │ Clients │───────▶│ Nginx (LB)  │───────▶│  app-1  │  app-2           │ │
│   │ (HTTP)  │        │ :80         │        │  (Active/Active)           │ │
│   └─────────┘        └─────────────┘        │  или                       │ │
│                                             │  app-1 + standby           │ │
│                                             │  (Active/Passive)          │ │
│                                             └────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Быстрый старт

### Требования

- Docker & Docker Compose
- Go 1.21+ (для локальной разработки)

### Запуск всей архитектуры

```bash
# Запустить основной стек (Kafka + Nginx LB + 2 инстанса сервиса)
./scripts/deploy.sh start

# Запустить генератор событий
./scripts/deploy.sh producer-start

# Запустить всё (включая мониторинг)
./scripts/deploy.sh full

# Остановить
./scripts/deploy.sh stop

# Посмотреть статус
./scripts/deploy.sh status
```

### Или через Makefile

```bash
make kafka-up         # Запустить стек
make producer-start   # Запустить producer
make full-stack       # Запустить всё
```

## Endpoints

| URL | Описание |
|-----|----------|
| http://localhost | API через Load Balancer |
| http://localhost/health | Health check |
| http://localhost/stats | Статистика сервиса |
| http://localhost/metrics | Prometheus метрики |
| http://localhost:8090 | Kafka UI |
| http://localhost:9090 | Prometheus |
| http://localhost:3000 | Grafana (admin/admin) |

## API

```bash
# Создание события (напрямую через HTTP)
curl -X POST http://localhost/audit/event \
  -H "Content-Type: application/json" \
  -d '{
    "timestamp": "2025-11-29T10:30:45Z",
    "user": "admin",
    "event_type": "CREATE",
    "server_address": "192.168.1.10:8080",
    "info": {"resource_type": "document", "resource_id": "doc-1"}
  }'

# Получить событие
curl http://localhost/audit/event/{id}

# Поиск событий
curl "http://localhost/audit/events?event_type=CREATE&limit=10"

# Статистика сервиса
curl http://localhost/stats
```

## Балансировка нагрузки

### Active/Active (по умолчанию)

Оба инстанса (app-1, app-2) обрабатывают запросы:

```bash
./scripts/deploy.sh active-active
```

### Active/Passive (Failover)

Один активный, один в standby:

```bash
./scripts/deploy.sh active-passive
```

## Producer (Генератор событий)

Mock сервис, генерирующий случайные события аудита в Kafka:

```bash
# Запустить producer
./scripts/deploy.sh producer-start

# Посмотреть логи
docker-compose --profile producer logs -f producer

# Остановить
./scripts/deploy.sh producer-stop
```

Параметры producer:
- `-brokers` - адреса Kafka брокеров
- `-topic` - топик для событий
- `-interval` - интервал между событиями (default: 1s)
- `-burst` - количество событий за интервал (default: 1)

## Структура проекта

```
audit_service/
├── cmd/
│   ├── server/              # Основной сервис
│   │   └── main.go
│   └── producer/            # Mock producer
│       ├── main.go
│       └── Dockerfile
├── internal/
│   ├── api/                 # HTTP handlers
│   ├── config/              # Конфигурация
│   ├── kafka/               # Kafka consumer
│   ├── metrics/             # Prometheus метрики
│   ├── repository/          # Работа с БД
│   └── service/             # Бизнес-логика
├── nginx/
│   ├── nginx.conf           # Active/Active config
│   └── nginx-active-passive.conf
├── monitoring/
│   ├── prometheus/
│   └── grafana/
├── migrations/
├── scripts/
│   └── deploy.sh            # Скрипт деплоя
├── docker-compose.yaml
├── Dockerfile
└── Makefile
```

## Команды deploy.sh

```bash
./scripts/deploy.sh start           # Запустить основной стек
./scripts/deploy.sh stop            # Остановить всё
./scripts/deploy.sh restart         # Перезапустить
./scripts/deploy.sh status          # Статус сервисов

./scripts/deploy.sh producer-start  # Запустить producer
./scripts/deploy.sh producer-stop   # Остановить producer

./scripts/deploy.sh active-active   # Режим Active/Active
./scripts/deploy.sh active-passive  # Режим Active/Passive

./scripts/deploy.sh monitoring      # Запустить мониторинг
./scripts/deploy.sh full            # Запустить всё

./scripts/deploy.sh clean           # Удалить всё (с volumes)
```

## Makefile команды

```bash
make help              # Справка
make kafka-up          # Запустить Kafka стек
make producer-start    # Запустить producer
make full-stack        # Запустить всё
make lb-active-active  # Active/Active режим
make lb-active-passive # Active/Passive режим
```

## Конфигурация

### Environment переменные

```bash
# Server
SERVER_HOST=0.0.0.0
SERVER_PORT=8080

# Database
DB_HOST=postgres
DB_PORT=5432
DB_NAME=audit_service
DB_USER=postgres
DB_PASSWORD=postgres

# Kafka
KAFKA_ENABLED=true
KAFKA_BROKERS=kafka:9092
KAFKA_TOPIC=audit-events
KAFKA_GROUP_ID=audit-service

# Logging
LOG_LEVEL=info
LOG_FORMAT=json
```

## Типы событий

- `CREATE` - создание ресурса
- `UPDATE` - обновление ресурса
- `DELETE` - удаление ресурса
- `LOGIN` - вход пользователя
- `LOGOUT` - выход пользователя
