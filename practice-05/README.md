
# Практическое занятие №5

## Подключение к PostgreSQL через database/sql. INSERT и SELECT

### Цель работы

Освоить подключение Go-приложения к PostgreSQL через `database/sql`,
научиться выполнять параметризованные SQL-запросы INSERT и SELECT,
работа с транзакциями, контекстами и пулом соединений.

## 1. Структура проекта

```text
practice-05/
├── main.go
├── db.go
├── repository.go
├── go.mod
├── go.sum
├── .env.example
└── README.md
```

Настоящий файл `.env` содержит параметры подключения и не включается в Git.

## 2. Подготовка базы данных

Создаём базу данных:

```sql
CREATE DATABASE todo;
```

Подключаемся к ней через psql:

```text
\c todo
```

Создаём таблицу:

```sql
CREATE TABLE IF NOT EXISTS tasks (
    id         SERIAL PRIMARY KEY,
    title      TEXT NOT NULL,
    done       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

Проверяем содержимое:

```sql
SELECT * FROM tasks ORDER BY id;
```

## 3. Подключение Go к PostgreSQL

В файле `db.go` реализована функция `openDB()`.

Для подключения используется `sql.Open("pgx", dsn)`.

Параметры подключения считываются из переменной окружения
`DATABASE_URL`, которую можно задать в файле `.env`.

Пример `.env`:

```dotenv
DATABASE_URL=postgres://postgres:YOUR_PASSWORD@localhost:5432/todo?sslmode=disable
```
Подключение проверяется с помощью `PingContext()` и таймаута 2 секунды.

## 4. Операции с базой данных

### 4.1. Создание задачи — INSERT

В `repository.go` реализована функция:

```go
CreateTask(ctx context.Context, title string) (int, error)
```

SQL-запрос:

```sql
INSERT INTO tasks (title)
VALUES ($1)
RETURNING id;
```

Параметр `$1` позволяет безопасно передавать значение названия задачи.

### 4.2. Получение задач — SELECT

Реализована функция:

```go
ListTasks(ctx context.Context) ([]Task, error)
```

SQL-запрос:

```sql
SELECT id, title, done, created_at
FROM tasks
ORDER BY id;
```

Данные считываются с помощью `QueryContext()`, `rows.Next()` и `rows.Scan()`.

## 5. Проверочные задания

### 5.1. Фильтрация задач по статусу

Реализована функция:

```go
ListDone(ctx context.Context, done bool) ([]Task, error)
```

Используется параметризованный SQL-запрос:

```sql
SELECT id, title, done, created_at
FROM tasks
WHERE done = $1
ORDER BY id;
```

Функция возвращает только выполненные или невыполненные задачи.

### 5.2. Поиск задачи по ID

Реализована функция:

```go
FindByID(ctx context.Context, id int) (*Task, error)
```

SQL-запрос:

```sql
SELECT id, title, done, created_at
FROM tasks
WHERE id = $1;
```

Для получения одной записи применяется `QueryRowContext()`.

Если запись отсутствует, возвращается ошибка `sql.ErrNoRows`.

### 5.3. Массовая вставка через транзакцию

Реализована функция:

```go
CreateMany(ctx context.Context, titles []string) error
```

Для массовой вставки используются:

- `BeginTx()` — начало транзакции;
- `ExecContext()` — выполнение INSERT;
- `Commit()` — подтверждение изменений;
- `Rollback()` — отмена при ошибке.

Транзакция обеспечивает атомарность: все вставки фиксируются
вместе либо отменяются при ошибке.

### 5.4. Настройка пула соединений

В `db.go` установлены параметры:

```go
db.SetMaxOpenConns(10)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(30 * time.Minute)
```
Для наблюдения за пулом используется `db.Stats()`.

## 6. Запуск приложения

Установить PostgreSQL и создать базу `todo` с таблицей `tasks`.

Создать `.env` на основе `.env.example`, указав свои параметры подключения.

Из папки `practice-05` выполнить:

```powershell
go mod download
go run .
```

Программа:

1. Подключается к PostgreSQL.
2. Добавляет три задачи через INSERT.
3. Выводит список задач через SELECT.
4. Показывает задачи с `done=false`.
5. Находит задачу по ID.
6. Добавляет несколько задач в рамках транзакции.
7. Выводит статистику пула соединений.

При каждом запуске тестовые задачи добавляются заново.

## 7. Проверка

Проверка форматирования, статического анализа и сборки:

```powershell
go fmt ./...
go vet ./...
go build .
```

Проверка записей непосредственно в PostgreSQL:

```sql
SELECT id, title, done, created_at
FROM tasks
ORDER BY id;
```

Успешного выполнения:

- В консоли появляется `Connected to PostgreSQL`.
- Выводятся сообщения `Inserted task id=...`.
- Список задач читается из PostgreSQL.
- Фильтрация по `done` работает.
- Поиск по ID возвращает нужную задачу.
- Массовая вставка завершается успешным `Commit`.
- Выводится статистика пула соединений.

## 8. Ответы на контрольные вопросы

### Что такое пул соединений и зачем он нужен?

`*sql.DB` управляет пулом соединений с базой данных.
Пул позволяет повторно использовать подключения вместо создания
нового соединения для каждого SQL-запроса.

### Почему используются плейсхолдеры $1, $2?

Плейсхолдеры отделяют текст SQL-запроса от передаваемых данных.
Это предотвращает SQL-инъекции через значения параметров.

### Чем отличаются Query, QueryRow и Exec?

- `Query` — выполняет запрос и возвращает несколько строк.
- `QueryRow` — используется для получения одной строки.
- `Exec` — выполняет запрос без получения набора строк результата.

### Зачем нужны транзакции?

Транзакции позволяют выполнить группу SQL-операций как единое целое.
При ошибке изменения можно отменить через `Rollback()`.

### Зачем нужен context.WithTimeout?

Он ограничивает допустимое время выполнения операций,
чтобы приложение не ожидало ответа базы данных бесконечно.

## 9. Вывод

В практической работе реализовано консольное Go-приложение,
подключающееся к PostgreSQL через `database/sql` и драйвер `pgx`.
```
