# Практическое занятие №8

## Работа с MongoDB: подключение, создание коллекции, CRUD-операции

### Цель работы

Изучить основные принципы документной базы данных MongoDB, освоить подключение к ней из Go с использованием официального драйвера, реализовать CRUD-операции для коллекции заметок и проверить работу REST API.

## 1. Используемые технологии

- Go
- MongoDB 7
- Docker Desktop и Docker Compose
- Официальный MongoDB Go Driver
- Маршрутизатор `chi/v5`
- `godotenv`
- PowerShell
- Visual Studio Code

## 2. Структура проекта

```text
practice-08/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── db/
│   │   └── mongo.go
│   └── notes/
│       ├── model.go
│       ├── repo.go
│       ├── handler.go
│       └── repo_test.go
├── screenshots/
│   ├── image.png
│   ├── image-1.png
│   ├── image-2.png
│   ├── image-3.png
│   ├── image-4.png
│   ├── image-5.png
│   └── image-6.png
├── docker-compose.yml
├── .env.example
├── go.mod
├── go.sum
└── README.md
```

## 3. Подготовка окружения

### Запуск MongoDB

Для запуска MongoDB используется Docker Compose.

Файл `docker-compose.yml`:

```yaml
services:
  mongo:
    image: mongo:7
    container_name: mongo-dev
    ports:
      - "127.0.0.1:27017:27017"
    environment:
      MONGO_INITDB_ROOT_USERNAME: root
      MONGO_INITDB_ROOT_PASSWORD: secret
    volumes:
      - mongo_data:/data/db

volumes:
  mongo_data:
```

Запуск контейнера:

```powershell
docker compose up -d
```

Проверка:

```powershell
docker compose ps
docker exec mongo-dev mongosh -u root -p secret --authenticationDatabase admin --eval "db.adminCommand({ping:1})"
```

В случае успешного подключения MongoDB возвращает `ok: 1`.

### Настройка переменных окружения

Создать `.env` на основе `.env.example`:

```powershell
Copy-Item .env.example .env
```

Содержимое `.env.example`:

```dotenv
MONGO_URI=mongodb://root:secret@localhost:27017/?authSource=admin
MONGO_DB=pz8
HTTP_ADDR=:8080
```

Файл `.env` исключён из Git.

## 4. Реализация приложения

### Подключение к MongoDB

В файле `internal/db/mongo.go` реализовано подключение с использованием официального драйвера MongoDB.

Для ограничения времени операций применяется `context.WithTimeout()`. Доступность MongoDB проверяется методом `Ping()`.

### Модель данных

В `internal/notes/model.go` описана структура `Note`, содержащая:

- `ID` — уникальный ObjectID;
- `Title` — заголовок;
- `Content` — содержимое;
- `CreatedAt` — время создания;
- `UpdatedAt` — время обновления;
- `ExpiresAt` — необязательное время автоматического удаления.

### Репозиторий

Файл `internal/notes/repo.go` реализует следующие методы:

| Метод | Назначение |
|---|---|
| `Create()` | Создание документа |
| `ByID()` | Получение документа по ID |
| `List()` | Получение списка, поиск и пагинация |
| `Update()` | Частичное обновление |
| `Delete()` | Удаление документа |

Также создаются индексы MongoDB:

- уникальный индекс `title_1` для предотвращения дублирования заголовков;
- TTL-индекс `expiresAt_1` для автоматического удаления документов после истечения срока их действия.

### HTTP API

| HTTP-метод | Маршрут | Описание |
|---|---|---|
| GET | `/health` | Проверка работы сервера |
| POST | `/api/v1/notes` | Создание заметки |
| GET | `/api/v1/notes` | Список заметок |
| GET | `/api/v1/notes/{id}` | Получение заметки |
| PATCH | `/api/v1/notes/{id}` | Частичное обновление |
| DELETE | `/api/v1/notes/{id}` | Удаление |

Список поддерживает параметры `q`, `limit` и `skip` для поиска и пагинации.

## 5. Запуск приложения

Из папки `practice-08`:

```powershell
docker compose up -d
go mod download
go run ./cmd/api
```

HTTP-сервер запускается по адресу:

`http://localhost:8080`

Проверка работоспособности:

```powershell
curl.exe http://localhost:8080/health
```

Ожидаемый ответ:

```json
{"status":"ok"}
```

## 6. Проверка CRUD-операций

### 6.1. Создание заметки — POST

```powershell
$body = '{"title":"First note","content":"Hello Mongo!"}'

Invoke-RestMethod `
    -Uri "http://localhost:8080/api/v1/notes" `
    -Method POST `
    -ContentType "application/json" `
    -Body $body
```

Ожидаемый HTTP-статус: `201 Created`.

![Создание заметки](screenshots/image.png)

### 6.2. Получение списка — GET

```powershell
Invoke-RestMethod "http://localhost:8080/api/v1/notes"
```

Ожидаемый HTTP-статус: `200 OK`.

![Получение списка](screenshots/image-1.png)

### 6.3. Поиск и пагинация

```powershell
Invoke-RestMethod "http://localhost:8080/api/v1/notes?limit=5&skip=0&q=first"
```

Параметр `q` задаёт поиск по заголовку без учёта регистра.

![Поиск заметок](screenshots/image-2.png)

### 6.4. Получение заметки по ID

```powershell
Invoke-RestMethod "http://localhost:8080/api/v1/notes/OBJECT_ID"
```

Вместо `OBJECT_ID` необходимо указать идентификатор существующей заметки.

![Получение по ID](screenshots/image-3.png)

### 6.5. Частичное обновление — PATCH

```powershell
$body = '{"content":"Updated content"}'

Invoke-RestMethod `
    -Uri "http://localhost:8080/api/v1/notes/OBJECT_ID" `
    -Method PATCH `
    -ContentType "application/json" `
    -Body $body
```

Изменяется только переданное поле `content`.

Ожидаемый HTTP-статус: `200 OK`.

![Обновление заметки](screenshots/image-4.png)

### 6.6. Удаление — DELETE

```powershell
Invoke-RestMethod `
    -Uri "http://localhost:8080/api/v1/notes/OBJECT_ID" `
    -Method DELETE
```

При успешном удалении возвращается `204 No Content`.

![Удаление заметки](screenshots/image-5.png)

### 6.7. Проверка обработки ошибок

При попытке получить удалённую заметку сервер возвращает:

```json
{"error":"not_found"}
```

HTTP-статус: `404 Not Found`.

Повторное создание заметки с уже существующим заголовком приводит к ошибке `409 Conflict`.

![Обработка ошибок](screenshots/image-6.png)

## 7. Дополнительное задание: TTL-индекс

Для автоматического удаления устаревших документов добавлено поле `expiresAt`.

В MongoDB создаётся TTL-индекс:

```javascript
db.notes.createIndex(
    { expiresAt: 1 },
    { expireAfterSeconds: 0 }
)
```

При создании новой заметки устанавливается время окончания срока действия.

После наступления времени `expiresAt` документ становится кандидатом на автоматическое удаление фоновым механизмом MongoDB.

Удаление не гарантируется строго в момент истечения TTL.

Проверка индексов:

```javascript
use pz8
db.notes.getIndexes()
```

## 8. Автоматическое тестирование

В `internal/notes/repo_test.go` реализован тест `TestNotesCRUD`.

Проверяются операции:

- создание заметки;
- получение по ObjectID;
- поиск в коллекции;
- изменение содержимого;
- удаление;
- получение ошибки `ErrNotFound` после удаления.

Для тестирования создаётся отдельная временная база `pz8_test_...`, которая удаляется после завершения теста.

Запуск:

```powershell
go test ./... -v
```

Дополнительная проверка:

```powershell
go fmt ./...
go vet ./...
go build ./cmd/api
```

## 9. Ответы на контрольные вопросы

**1. Чем документная модель MongoDB отличается от реляционной?**

В реляционных базах информация хранится в таблицах с определённой структурой. MongoDB использует коллекции BSON-документов, которые могут содержать вложенные объекты и различаться по набору полей. Такой подход удобен для данных с изменяемой структурой.

**2. Что такое ObjectID и зачем нужен `_id`?**

`_id` — уникальный идентификатор документа. ObjectID представляет собой 12-байтовое значение, обычно отображаемое в виде 24 шестнадцатеричных символов. В Go для проверки и преобразования используется `primitive.ObjectIDFromHex()`.

**3. Какие CRUD-операции предоставляет драйвер MongoDB?**

Для создания применяются `InsertOne()` и `InsertMany()`, для чтения — `FindOne()` и `Find()`, для обновления — `UpdateOne()`, `UpdateMany()`, `FindOneAndUpdate()`, для удаления — `DeleteOne()` и `DeleteMany()`. Операторы обновления включают `$set`, `$inc`, `$push` и `$pull`.

**4. Как устроены индексы в MongoDB?**

Индексы ускоряют поиск документов по определённым полям. Уникальный индекс создаётся с параметром `unique: true` и запрещает повторение индексируемого значения. При попытке вставить дубликат MongoDB возвращает ошибку duplicate key.

**5. Зачем нужен `context.WithTimeout()`?**

Он ограничивает длительность операции с базой данных. Если время истекло, контекст отменяется, и операция возвращает ошибку, что позволяет приложению не ожидать ответа бесконечно.

## 10. Примеры запросов 

![alt text](screenshots/image.png)

![alt text](screenshots/image-1.png)

![alt text](screenshots/image-2.png)

![alt text](screenshots/image-3.png)

![alt text](screenshots/image-4.png)

![alt text](screenshots/image-5.png)

![alt text](screenshots/image-6.png)

