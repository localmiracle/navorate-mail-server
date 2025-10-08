.PHONY: build run test clean

# Сборка проекта
build:
	go build -o mail-server cmd/server/main.go

# Запуск сервера
run:
	go run cmd/server/main.go

# Запуск в режиме разработки
dev:
	go run cmd/server/main.go

# Тестирование SMTP
test-smtp:
	go run test_smtp.go

# Очистка
clean:
	rm -f mail-server
	rm -f mail.db

# Установка зависимостей
deps:
	go mod tidy
	go mod download

# Форматирование кода
fmt:
	go fmt ./...

# Проверка кода
lint:
	go vet ./...

# Полная сборка и запуск
all: deps build run
