# Mail Server

Универсальный почтовый сервер на Go с веб-интерфейсом для управления виртуальными email адресами.

## 🎯 Функциональность

- **SMTP сервер** - принимает входящие письма
- **Виртуальные адреса** - создание неограниченного количества email адресов
- **Автоматическая переадресация** - все письма попадают в один интерфейс
- **Real-time обновления** - WebSocket для мгновенных уведомлений
- **REST API** - для интеграции с фронтендом
- **Поиск и фильтрация** - по отправителю, теме, дате

## 🚀 Быстрый старт

### 1. Установка зависимостей

```bash
go mod tidy
```

### 2. Запуск сервера

```bash
go run cmd/server/main.go
```

### 3. Настройка переменных окружения (опционально)

```bash
export SMTP_DOMAIN="mydomain.com"
export MAIN_MAIL="main@mydomain.com"
export SERVER_PORT="8080"
export SMTP_PORT="25"
```

## 📡 API Endpoints

### Письма
- `GET /api/mails` - список писем с пагинацией
- `GET /api/mails/:id` - получить письмо по ID
- `PUT /api/mails/:id/read` - отметить как прочитанное
- `DELETE /api/mails/:id` - удалить письмо
- `GET /api/stats` - статистика

### Виртуальные адреса
- `GET /api/virtual-addresses` - список адресов
- `POST /api/virtual-addresses` - создать адрес
- `PUT /api/virtual-addresses/:id` - обновить адрес
- `DELETE /api/virtual-addresses/:id` - удалить адрес
- `POST /api/virtual-addresses/generate` - сгенерировать случайный адрес

### WebSocket
- `GET /ws` - подключение к WebSocket

## 🔧 Конфигурация

По умолчанию сервер использует следующие настройки:

- **HTTP API**: `localhost:8080`
- **SMTP**: `localhost:25`
- **WebSocket**: `localhost:8081`
- **База данных**: SQLite (`./mail.db`)

## 📧 Как это работает

1. **Создаете виртуальный адрес**: `random1@mydomain.com`
2. **Используете его для регистрации** на сайтах
3. **Письма автоматически переадресовываются** на `main@mydomain.com`
4. **Все письма отображаются** в едином интерфейсе
5. **Видите откуда пришло письмо** по виртуальному адресу

## 🛠 Разработка

### Структура проекта

```
mail-server/
├── cmd/server/          # Точка входа
├── internal/
│   ├── config/          # Конфигурация
│   ├── handlers/        # HTTP handlers
│   ├── models/          # Модели данных
│   ├── services/        # Бизнес-логика
│   └── websocket/       # WebSocket hub
├── pkg/
│   ├── database/        # Работа с БД
│   └── smtp/           # SMTP сервер
└── web/                # Фронтенд (React)
```

### Добавление новых функций

1. Создайте модель в `internal/models/`
2. Добавьте миграцию в `pkg/database/`
3. Создайте handler в `internal/handlers/`
4. Добавьте роут в `cmd/server/main.go`

## 🐳 Docker (опционально)

```bash
docker build -t mail-server .
docker run -p 8080:8080 -p 25:25 mail-server
```

## 📝 Лицензия

MIT License
