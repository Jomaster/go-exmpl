# Go Starter Template

Шаблон для быстрого старта Go-проектов с модульной архитектурой.

## Стек технологий

- **Роутер**: [httprouter](https://github.com/julienschmidt/httprouter)
- **База данных**: SQLite (через [go-sqlite3](https://github.com/mattn/go-sqlite3))
- **Конфигурация**: YAML
- **Шаблоны**: html/template

## Структура проекта

```
.
├── cmd/
│   └── server/
│       └── main.go          # Точка входа
├── internal/
│   ├── config/
│   │   └── config.go        # Загрузка конфигурации
│   ├── database/
│   │   └── database.go      # Подключение к БД, миграции
│   ├── handlers/
│   │   └── handlers.go      # HTTP-обработчики
│   ├── middleware/
│   │   └── middleware.go     # Middleware (логирование, recovery, CORS)
│   ├── models/
│   │   └── models.go        # Модели данных
│   └── router/
│       └── router.go        # Настройка маршрутов
├── templates/
│   ├── index.html           # Главная страница
│   └── about.html           # Страница "О проекте"
├── static/
│   └── css/
│       └── style.css        # Стили
├── config.yaml              # Конфигурация
├── go.mod
├── Makefile
└── README.md
```

## Быстрый старт

### Установка зависимостей

```bash
make deps
```

### Запуск

```bash
make run
```

Или с помощью `go run`:

```bash
go run cmd/server/main.go
```

### Сборка

```bash
make build
```

Готовый бинарник будет в `bin/go-starter`.

### Режим разработки

Для hot-reload установите [air](https://github.com/air-verse/air):

```bash
go install github.com/air-verse/air@latest
make dev
```

## Конфигурация

Все настройки в файле `config.yaml`:

```yaml
server:
  port: 8080
  host: "localhost"

database:
  path: "./data/app.db"

templates:
  dir: "./templates"
  ext: ".html"

static:
  dir: "./static"
  prefix: "/static/"

logging:
  level: "info"
  file: "./logs/app.log"
```

## Маршруты

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/` | Главная страница |
| GET | `/about` | Страница "О проекте" |
| GET | `/api/health` | Проверка работоспособности |
| GET | `/api/users` | Список пользователей (API) |
| GET | `/static/*` | Статические файлы |

## Добавление нового модуля

1. Создайте пакет в `internal/yourmodule/`
2. Добавьте модели в `internal/models/`
3. Добавьте обработчики в `internal/handlers/`
4. Зарегистрируйте маршруты в `internal/router/router.go`
5. Добавьте шаблоны в `templates/`

## Лицензия

MIT
