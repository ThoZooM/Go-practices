
# Практическое занятие №6

## Использование ORM (GORM). Модели, миграции и связи между таблицами

## 1. Структура проекта

```text
practice-06/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── db/
│   │   └── postgres.go
│   ├── models/
│   │   └── models.go
│   └── http/
│       ├── router.go
│       └── handlers.go
├── .env.example
├── go.mod
├── go.sum
└── README.md
```

## 2. Описание ORM и GORM

ORM (Object–Relational Mapping) — технология сопоставления
объектов программы с таблицами реляционной базы данных.

GORM позволяет создавать и получать записи через структуры Go,
автоматически формируя SQL-запросы.

Преимущества:
- меньше шаблонного SQL-кода;
- удобная работа со связями;
- автоматическое создание таблиц;
- поддержка транзакций и типовых CRUD-операций.

Недостатки:
- возможные накладные расходы по сравнению с ручным SQL;
- для сложных запросов может потребоваться собственный SQL.

## 3. Подключение к PostgreSQL

Для практики создана отдельная база данных:

```sql
CREATE DATABASE pz6_gorm;
```

Подключение реализовано в `internal/db/postgres.go`
через GORM и драйвер PostgreSQL.

Параметры подключения читаются из переменной `DB_DSN`.

Пример `.env`:

```dotenv
DB_DSN=host=127.0.0.1 user=postgres password=YOUR_PASSWORD dbname=pz6_gorm port=5432 sslmode=disable
```

Настройки пула соединений:

```go
sqlDB.SetMaxOpenConns(20)
sqlDB.SetMaxIdleConns(10)
sqlDB.SetConnMaxLifetime(time.Hour)
```

## 4. Модели данных

Реализованы модели:

- `User` — пользователь, автор заметок.
- `Note` — заметка пользователя.
- `Tag` — тег для классификации заметок.

### Связь 1:N

Один пользователь может иметь много заметок.

В модели User:

```go
Notes []Note
```

В модели Note:

```go
UserID uint
User   User
```

Поле `UserID` выступает внешним ключом.

### Связь M:N

Одна заметка может иметь несколько тегов,
а один тег может использоваться в нескольких заметках.

В моделях Note и Tag используется тег:

```go
gorm:"many2many:note_tags;"
```

GORM создаёт промежуточную таблицу `note_tags`.

## 5. Автоматические миграции

В `cmd/server/main.go` вызывается:

```go
database.AutoMigrate(
    &models.User{},
    &models.Note{},
    &models.Tag{},
)
```

При запуске GORM автоматически создаёт
необходимые таблицы и связи.

Ожидаемые таблицы:

- `users`
- `notes`
- `tags`
- `note_tags`

Проверка через psql:

```sql
\dt
```

Просмотр структуры таблиц:

```sql
\d users
\d notes
\d tags
\d note_tags
```

## 6. REST API

Для маршрутизации используется библиотека Chi.

| Метод | URL | Описание |
|---|---|---|
| GET | /health | Проверка состояния сервера |
| POST | /users | Создание пользователя |
| POST | /notes | Создание заметки с тегами |
| GET | /notes/{id} | Получение заметки с автором и тегами |

### Создание пользователя

PowerShell:

```powershell
$body = @{
    name = "Alice"
    email = "alice@example.com"
} | ConvertTo-Json -Compress

Invoke-RestMethod `
    -Uri "http://localhost:8080/users" `
    -Method POST `
    -ContentType "application/json; charset=utf-8" `
    -Body ([System.Text.Encoding]::UTF8.GetBytes($body))
```

Ожидаемый HTTP-статус: `201 Created`.

### Создание заметки

```powershell
$body = @{
    title = "Первая заметка"
    content = "Изучаем ORM GORM и PostgreSQL"
    userId = 1
    tags = @("go", "gorm")
} | ConvertTo-Json -Compress

Invoke-RestMethod `
    -Uri "http://localhost:8080/notes" `
    -Method POST `
    -ContentType "application/json; charset=utf-8" `
    -Body ([System.Text.Encoding]::UTF8.GetBytes($body))
```

Значение `userId` должно соответствовать ID
существующего пользователя.

Ожидаемый HTTP-статус: `201 Created`.

### Получение заметки

```powershell
Invoke-RestMethod `
    -Uri "http://localhost:8080/notes/1" `
    -Method GET |
    ConvertTo-Json -Depth 6
```

Ожидаемый HTTP-статус: `200 OK`.

## 7. Загрузка связей через Preload

Для получения заметки с автором и тегами используется:

```go
db.Preload("User").
    Preload("Tags").
    First(&note, id)
```

`Preload("User")` загружает данные автора.

`Preload("Tags")` загружает связанные теги
через таблицу `note_tags`.

## 8. Проверка связей через PostgreSQL

Связь пользователя и заметок:

```sql
SELECT
    u.name,
    n.title
FROM users u
JOIN notes n ON n.user_id = u.id;
```

Связь заметок и тегов:

```sql
SELECT
    n.title,
    t.name
FROM notes n
JOIN note_tags nt ON nt.note_id = n.id
JOIN tags t ON t.id = nt.tag_id;
```

## 9. Обработка ошибок

Реализованы следующие проверки:

| Ситуация | HTTP-статус |
|---|---|
| Успешный GET | 200 |
| Создание пользователя или заметки | 201 |
| Некорректный запрос | 400 |
| Некорректный ID | 400 |
| Отсутствующая заметка | 404 |
| Повторный email | 409 |
| Внутренняя ошибка сервера | 500 |

Пример JSON-ошибки:

```json
{
  "error": "note not found"
}
```

## 10. Запуск проекта

Необходимо запустить PostgreSQL
и создать базу `pz6_gorm`.

Затем создать файл `.env` по образцу `.env.example`.

Из папки `practice-06` выполнить:

```powershell
go mod download
go run ./cmd/server
```

После успешного запуска сервер будет доступен
по адресу:

http://localhost:8080

Проверка:

```powershell
curl.exe -i http://localhost:8080/health
```

Ожидаемый ответ:

```json
{"status":"ok"}
```

## 11. Ответы на контрольные вопросы

### 1. Что такое ORM и зачем она нужна, если есть database/sql?

ORM сопоставляет структуры Go с таблицами базы данных.

Преимущества:
- сокращение объёма SQL-кода;
- удобная работа со связанными моделями;
- автоматическое создание таблиц.

Недостатки:
- накладные расходы при выполнении запросов;
- необходимость использовать SQL для сложных операций.

### 2. Как описываются связи 1:N и M:N?

Для связи 1:N используются поле `Notes []Note`
в модели User и внешний ключ `UserID` в модели Note.

Для связи M:N применяется тег
`gorm:"many2many:note_tags;"`.

### 3. Что делает AutoMigrate?

AutoMigrate создаёт недостающие таблицы,
столбцы, индексы и связи по моделям Go.

Для сложных изменений схемы и контролируемого
обновления производственной БД требуются
отдельные миграции.

### 4. Чем Preload отличается от First и Find?

First получает одну основную запись,
Find — набор записей.

Preload дополнительно загружает связанные модели,
например автора заметки и её теги.

### 5. Как обрабатывать нарушение уникального индекса?

Если создаётся пользователь с уже существующим
email, PostgreSQL возвращает ошибку нарушения
уникального ограничения.

Для PostgreSQL это SQLSTATE 23505
(unique_violation).

В текущем обработчике создания пользователя
ошибка GORM приводит к HTTP 409 Conflict.

В более сложном приложении следует отдельно
распознавать ошибку уникальности и отличать её
от других ошибок базы данных.

## 12. Вывод

В практической работе реализован REST-сервис на Go
с использованием ORM GORM и PostgreSQL.

Созданы модели User, Note и Tag, настроены
автоматические миграции и связи 1:N и M:N.

Реализованы HTTP-обработчики для создания
пользователей и заметок, а также получения
заметок вместе со связанными данными через Preload.

```
