# Organizational Structure API

REST API для управления организационной структурой: подразделения (дерево с самоссылкой) и сотрудники.

## Стек

- **Go 1.25+**, стандартный `net/http` (роутинг через `http.ServeMux`)
- **PostgreSQL** + **GORM**
- Миграции через **goose** (встроены в бинарник через `embed`)
- Логирование — **zap**
- Тесты — **httptest** + **testify**
- **Docker** / **docker-compose**

## Архитектура

```
cmd/
  api/            entrypoint HTTP-сервера
  migrate/        entrypoint для запуска миграций (goose)
internal/
  core/
    app/          сборка зависимостей и запуск сервера
    config/       конфигурация из переменных окружения
    database/     подключение к PostgreSQL (GORM)
    domain/       доменные модели и ошибки
    logger/       zap-логгер
  features/
    department/
      repository/ работа с БД (GORM)
      service/    бизнес-логика + интерфейс репозитория
      transport/http/  хэндлеры, роутер, DTO + интерфейс сервиса
    employee/
      repository/
      service/
      transport/http/
migrations/       SQL-миграции goose
```

## Запуск через docker-compose

```bash
cp .env.example .env   # при необходимости отредактируйте значения
docker compose up --build
```

Поднимаются три сервиса:
1. `postgres` — база данных.
2. `migrate` — применяет миграции и завершается.
3. `api` — HTTP-сервер на `http://localhost:8080` (стартует после успешных миграций).

## Локальный запуск

```bash
cp .env.example .env
docker compose up -d postgres      # только база
make migrate-up                    # применить миграции
make run                           # запустить API
```

## Конфигурация

| Переменная    | По умолчанию   | Описание                |
|---------------|----------------|-------------------------|
| `HTTP_PORT`   | `8080`         | порт HTTP-сервера       |
| `LOG_LEVEL`   | `info`         | уровень логирования zap |
| `DB_HOST`     | `localhost`    | хост PostgreSQL         |
| `DB_PORT`     | `5432`         | порт PostgreSQL         |
| `DB_USER`     | `postgres`     | пользователь            |
| `DB_PASSWORD` | `postgres`     | пароль                  |
| `DB_NAME`     | `orgstructure` | имя БД                  |
| `DB_SSLMODE`  | `disable`      | sslmode                 |

## API

### 1. Создать подразделение

```
POST /departments/
Content-Type: application/json

{ "name": "Backend", "parent_id": null }
```
`201 Created` — объект подразделения.

### 2. Создать сотрудника в подразделении

```
POST /departments/{id}/employees/
Content-Type: application/json

{ "full_name": "Иван Иванов", "position": "Engineer", "hired_at": "2024-01-15" }
```
`201 Created` — объект сотрудника. `404`, если подразделение не существует.

### 3. Получить подразделение (детали + сотрудники + поддерево)

```
GET /departments/{id}?depth=2&include_employees=true
```
- `depth` — глубина вложенных подразделений, 1..5 (по умолчанию 1).
- `include_employees` — включать ли сотрудников (по умолчанию `true`), сортировка по `created_at`.

Ответ:
```json
{
  "department": { "id": 1, "name": "Backend", "parent_id": null, "created_at": "..." },
  "employees": [ ... ],
  "children": [ { "department": {...}, "employees": [...], "children": [...] } ]
}
```

### 4. Переместить / переименовать подразделение

```
PATCH /departments/{id}
Content-Type: application/json

{ "name": "Platform", "parent_id": 5 }
```
Оба поля опциональны. `parent_id: null` делает подразделение корневым.

### 5. Удалить подразделение

```
DELETE /departments/{id}?mode=cascade
DELETE /departments/{id}?mode=reassign&reassign_to_department_id=7
```
- `cascade` — удаляет подразделение, его сотрудников и всё поддерево (каскад на уровне БД через `ON DELETE CASCADE`).
- `reassign` — переводит сотрудников удаляемого поддерева в `reassign_to_department_id`, затем удаляет поддерево.

`204 No Content`.

## Бизнес-правила и коды ответов

- Создание сотрудника в несуществующем подразделении → `404`.
- `name` подразделения: непустой, 1..200 символов, триммится по краям, уникален в пределах одного `parent_id`. Дубликат → `409 Conflict`.
- `full_name`, `position`: непустые, 1..200 символов.
- Подразделение не может быть родителем самого себя → `400`.
- Перемещение подразделения внутрь собственного поддерева (цикл) → `409 Conflict`.
- Невалидный `depth` (вне 1..5) → `400`.

## Тесты

```bash
make test
```