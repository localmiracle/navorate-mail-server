# Navorate Mail Server

Универсальный почтовый сервер с веб-интерфейсом для управления виртуальными email адресами.

## 🎯 Функциональность

- **SMTP сервер** - принимает входящие письма
- **Виртуальные адреса** - создание неограниченного количества email адресов
- **Автоматическая переадресация** - все письма попадают в один интерфейс
- **Real-time обновления** - WebSocket для мгновенных уведомлений
- **REST API** - для интеграции с фронтендом
- **Поиск и фильтрация** - по отправителю, теме, дате

## 🚀 Быстрый старт

### 1. Клонирование репозитория

```bash
git clone https://github.com/YOUR_USERNAME/navorate-mail-server.git
cd navorate-mail-server
```

### 2. Установка зависимостей

**Frontend:**
```bash
npm install
```

**Backend:**
```bash
cd mail-server
go mod tidy
```

### 3. Запуск

**Backend (в одном терминале):**
```bash
cd mail-server
go run cmd/server/main.go
```

**Frontend (в другом терминале):**
```bash
npm run dev
```

### 4. Открыть браузер

Перейти на `http://localhost:5173`

## 📧 Как это работает

1. **Создаете виртуальный адрес**: `random1@navorate.com`
2. **Используете его для регистрации** на сайтах
3. **Письма автоматически переадресовываются** на `main@navorate.com`
4. **Все письма отображаются** в едином интерфейсе
5. **Видите откуда пришло письмо** по виртуальному адресу

## 🔧 Конфигурация

Создайте файл `.env` в папке `mail-server`:

```env
SMTP_DOMAIN=navorate.com
MAIN_MAIL=main@navorate.com
SERVER_PORT=8080
SMTP_PORT=25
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
- `POST /api/virtual-addresses/generate` - сгенерировать случайный адрес
- `PUT /api/virtual-addresses/:id` - обновить адрес
- `DELETE /api/virtual-addresses/:id` - удалить адрес

### WebSocket
- `ws://localhost:8080/ws` - подключение для real-time обновлений

## 🐳 Docker (опционально)

```bash
docker build -t navorate-mail-server .
docker run -p 8080:8080 -p 25:25 navorate-mail-server
```

## 🛠 Разработка

### Структура проекта

```
navorate-mail-server/
├── src/                    # React фронтенд
│   ├── components/         # UI компоненты
│   ├── pages/             # Страницы
│   └── services/          # API клиент
├── mail-server/           # Go бекенд
│   ├── cmd/server/        # Точка входа
│   ├── internal/          # Внутренние пакеты
│   └── pkg/              # Публичные пакеты
└── README.md
```

## 📝 Лицензия

MIT License

## 🤝 Вклад в проект

1. Fork репозитория
2. Создайте feature branch (`git checkout -b feature/amazing-feature`)
3. Commit изменения (`git commit -m 'Add amazing feature'`)
4. Push в branch (`git push origin feature/amazing-feature`)
5. Откройте Pull Request

## 📞 Поддержка

Если у вас есть вопросы или проблемы, создайте issue в репозитории.
