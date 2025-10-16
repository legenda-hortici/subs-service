# Subscriptions Service

**Subscriptions Service** — это сервис для управления подписками пользователей.  
Он позволяет:

- Добавлять новые подписки
- Получать список всех подписок с пагинацией
- Получать суммарную стоимость подписок за выбранный период
- Обновлять и удалять подписки
- Фильтровать подписки по пользователю и названию сервиса

---

## 🚀 Быстрый старт

### 1. Склонируйте репозиторий

```bash
  git clone https://github.com/legenda-hortici/subs-service.git
  cd subs-service
```
### 2. Создайте .env файл

Пример .env:
```bash
CONFIG_PATH=configs/service_config.yaml

POSTGRES_USER=postgres
POSTGRES_PASSWORD=password
POSTGRES_DB=subs_db
POSTGRES_HOST=postgres
POSTGRES_PORT=5432
POSTGRES_SSLMODE=disable

HTTP_PORT=8000
```

### 3. Создайте конфиг configs/service_config.yaml

Пример configs/service_config.yaml:

```yaml
env: "local"
server:
  host: "localhost"
  port: 8000
  timeout: 60s
  idle_timeout: 5s
database:
  host: "postgres"
  port: "5432"
  name: "subs_db"
  user: "postgres"
  password: "password"
  ssl_mode: "disable"
  pool_max_conn: 10
  pool_max_conn_lifetime: "300s"
  pool_max_conn_idle_time: "150s"
```

### 4. Генерация Swagger-документации
```bash
  swag init --generalInfo cmd/subs-service/main.go --output docs --parseDependency --parseInternal
```

### 5. Запуск через Docker Compose
```bash
docker-compose up -d
```
- Поднимаются сервис и PostgreSQL.
- Swagger доступен на: http://localhost:8000/swagger/index.html
- Adminer для мониторинга базы данных: http://localhost:8080

## 📦 API

Все эндпоинты доступны на /api.

### 1. Получить все подписки
```bash
  GET /api/subscriptions?offset=0&limit=10
```
Пример ответа:
```json
    [
      {
        "id": 1,
        "service_name": "Netflix",
        "amount": 100,
        "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
        "date_start": "07-2025",
        "date_end": "08-2025"
      }
    ]
```

### 2. Добавить подписку
```bash
  POST /api/subscriptions
  Content-Type: application/json
```
Пример тела запроса:
```json
    {
        "service_name": "Yandex Plus",
        "amount": 400,
        "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
        "date_start": "07-2025",
        "date_end": "08-2025"
    }
```
Пример ответа:
```json
    {
        "id": 1,
        "code": 201,
        "message": "success"
    }
```

### 3. Получить подписку по ID
```bash
  GET /api/subscriptions/{id}
```

### 4. Обновить подписку по ID
```bash
  PUT /api/subscriptions/{id}
  Content-Type: application/json
```
Пример тела запроса:
```json
    {
        "service_name": "Yandex Plus",
        "amount": 450,
        "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
        "date_start": "07-2025",
        "date_end": "08-2025"
    }
```

### 5. Удалить подписку по ID
```bash
  DELETE /api/subscriptions/{id}
```

### 6. Получить суммарную стоимость подписок
```bash
   GET /api/subscriptions/total?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&service_name=Netflix&date_from=07-2025&date_to=09-2025
```
Пример ответа:
```json
    {
        "total_amount": 1000
    }
```
- user_id и service_name — необязательные фильтры.
- date_from и date_to — период в формате MM-YYYY.

### 🔗 Полезные ссылки

- Swagger: http://localhost:8000/swagger/index.html
- Adminer (PostgreSQL): http://localhost:8080

### ⚡ Особенности

Все даты подписок хранятся в формате MM-YYYY

Подписки могут быть с конечной датой (date_end) или без неё (активная подписка)

Проверка на корректность периодов подписки (date_start < date_end) выполняется на сервисном уровне

### 🛠️ Требования

Docker & Docker Compose

Go >= 1.21

PostgreSQL (поднимается через Docker Compose)

### 🧪 Тестирование

Для unit-тестов используется pgxmock