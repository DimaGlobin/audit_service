# Спецификация сервиса аудита

## Описание
Сервис аудита предназначен для сбора и хранения событий, происходящих в распределенной системе. Сервис предоставляет REST API для добавления событий и их последующего поиска.

## Эндпоинты
1. `POST /audit/event` - добавление события
2. `GET /audit/event/{id}` - получение события по ID
3. `GET /audit/events` - получение событий с фильтрацией

**Протокол**: HTTP/1.0, HTTP/1.1 (обязательно), HTTP/2, HTTP/3 (опционально)

---

## Структура события

```json
{
  "timestamp": "string",       // required, ISO 8601 формат
  "user": "string",            // required, идентификатор пользователя
  "event_type": "string",      // required, тип события
  "server_address": "string",  // required, адрес сервера источника
  "info": {}                   // required, информация о событии (структура зависит от типа)
}
```

---

## Типы событий и структура поля `info`

### 1. `CREATE` - создание ресурса
```json
{
  "event_type": "CREATE",
  "info": {
    "resource_type": "string",   // тип ресурса (user, document, order и т.д.)
    "resource_id": "string",     // идентификатор созданного ресурса
    "data": {}                   // данные созданного ресурса
  }
}
```

### 2. `UPDATE` - обновление ресурса
```json
{
  "event_type": "UPDATE",
  "info": {
    "resource_type": "string",   // тип ресурса
    "resource_id": "string",     // идентификатор ресурса
    "changes": [                 // массив изменений
      {
        "field": "string",       // имя поля
        "old_value": "any",      // старое значение
        "new_value": "any"       // новое значение
      }
    ]
  }
}
```

### 3. `DELETE` - удаление ресурса
```json
{
  "event_type": "DELETE",
  "info": {
    "resource_type": "string",   // тип ресурса
    "resource_id": "string",     // идентификатор удаленного ресурса
    "reason": "string"           // optional, причина удаления
  }
}
```

### 4. `LOGIN` - вход пользователя
```json
{
  "event_type": "LOGIN",
  "info": {
    "success": "boolean",        // успешность входа
    "login": "string",           // логин пользователя
    "ip_address": "string"       // IP адрес клиента
  }
}
```

### 5. `LOGOUT` - выход пользователя
```json
{
  "event_type": "LOGOUT",
  "info": {
    "session_id": "string",      // идентификатор сессии
    "session_duration": "number" // длительность сессии в секундах
  }
}
```

---

## API Эндпоинты

### POST /audit/event

Добавление нового события в систему аудита.

**Request:**
```http
POST /audit/event HTTP/1.1
Content-Type: application/json

{
  "timestamp": "2025-11-29T10:30:45.123456",
  "user": "user123",
  "event_type": "CREATE",
  "server_address": "192.168.1.10:8080",
  "info": {
    "resource_type": "document",
    "resource_id": "doc-456",
    "data": {
      "title": "New Document",
      "author": "user123"
    }
  }
}
```

**Response:**
```http
HTTP/1.1 201 Created
Content-Type: application/json

{
  "status": "success",
  "event_id": "evt-789"
}
```

---

### GET /audit/event/{id}

Получение конкретного события по его идентификатору.

**Request:**
```http
GET /audit/event/evt-789 HTTP/1.1
```

**Response:**
```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "event_id": "evt-789",
  "timestamp": "2025-11-29T10:30:45.123456",
  "user": "user123",
  "event_type": "CREATE",
  "server_address": "192.168.1.10:8080",
  "info": {
    "resource_type": "document",
    "resource_id": "doc-456",
    "data": {
      "title": "New Document",
      "author": "user123"
    }
  }
}
```

**Error Response (404):**
```http
HTTP/1.1 404 Not Found
Content-Type: application/json

{
  "status": "error",
  "message": "Event not found",
  "details": "Event with ID 'evt-789' does not exist"
}
```

---

### GET /audit/events

Получение событий с фильтрацией и пагинацией.

**Query Parameters:**

| Параметр | Тип | Описание |
|----------|-----|----------|
| `ts_start` | string | Начало временного интервала (ISO 8601) |
| `ts_end` | string | Конец временного интервала (ISO 8601) |
| `ts` | string | Точное время события (несовместимо с ts_start/ts_end) |
| `user` | string | Фильтр по пользователю (можно указать несколько через запятую) |
| `event_type` | string | Фильтр по типу события (можно указать несколько через запятую) |
| `server_address` | string | Фильтр по адресу сервера (можно указать несколько через запятую) |
| `resource_type` | string | Фильтр по типу ресурса из поля info |
| `resource_id` | string | Фильтр по ID ресурса из поля info |
| `limit` | integer | Максимальное количество результатов на странице (по умолчанию: 100, макс: 1000) |
| `page` | integer | Номер страницы (начинается с 1) |

**Request:**
```http
GET /audit/events?ts_start=2025-11-29T00:00:00&user=user123&event_type=CREATE,UPDATE&limit=50&page=1 HTTP/1.1
```

**Response:**
```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "total": 2,
  "page": 1,
  "limit": 50,
  "events": [
    {
      "event_id": "evt-789",
      "timestamp": "2025-11-29T10:30:45.123456",
      "user": "user123",
      "event_type": "CREATE",
      "server_address": "192.168.1.10:8080",
      "info": {
        "resource_type": "document",
        "resource_id": "doc-456",
        "data": {
          "title": "New Document",
          "author": "user123"
        }
      }
    },
    {
      "event_id": "evt-790",
      "timestamp": "2025-11-29T11:15:22.456789",
      "user": "user123",
      "event_type": "UPDATE",
      "server_address": "192.168.1.10:8080",
      "info": {
        "resource_type": "document",
        "resource_id": "doc-456",
        "changes": [
          {
            "field": "title",
            "old_value": "New Document",
            "new_value": "Updated Document"
          }
        ]
      }
    }
  ]
}
```

---

## Форматы времени

Поддерживаемые форматы timestamp:
- **ISO 8601**: `YYYY-MM-DDThh:mm:ss` (например, `2025-11-29T10:30:45`)
- **С микросекундами**: `YYYY-MM-DDThh:mm:ss.mmmmmm` (например, `2025-11-29T10:30:45.123456`)
- **С временной зоной**: `YYYY-MM-DDThh:mm:ss+hh:mm` (например, `2025-11-29T10:30:45+03:00`)
