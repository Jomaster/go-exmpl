.PHONY: build run clean test

# Переменные
APP_NAME=go-starter
BUILD_DIR=./bin
MAIN_FILE=./cmd/server/main.go

# Сборка
build:
	@echo "Сборка проекта..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_FILE)

# Запуск
run:
	go run $(MAIN_FILE)

# Запуск с пересборкой при изменениях (нужен air: go install github.com/air-verse/air@latest)
dev:
	air

# Очистка
clean:
	@echo "Очистка..."
	@rm -rf $(BUILD_DIR)
	@rm -f ./data/app.db
	@rm -f ./logs/app.log

# Тесты
test:
	go test ./... -v

# Установка зависимостей
deps:
	go mod tidy
	go mod download

# Форматирование кода
fmt:
	go fmt ./...
	goimports -w .

# Линтер (нужен golangci-lint)
lint:
	golangci-lint run

# Создание миграции (пример)
migrate:
	@echo "Миграции выполняются автоматически при запуске"

# Помощь
help:
	@echo "Доступные команды:"
	@echo "  make build    - Сборка проекта"
	@echo "  make run      - Запуск проекта"
	@echo "  make dev      - Запуск в режиме разработки (нужен air)"
	@echo "  make clean    - Очистка артефактов"
	@echo "  make test     - Запуск тестов"
	@echo "  make deps     - Установка зависимостей"
	@echo "  make fmt      - Форматирование кода"
	@echo "  make lint     - Проверка линтером"
