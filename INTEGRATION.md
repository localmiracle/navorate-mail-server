# Интеграция Mail Server с фронтендом

## 🎉 Что готово:

### Backend (Go)
- ✅ **SMTP сервер** на порту 25 - принимает письма
- ✅ **REST API** на порту 8080 - управление письмами и адресами
- ✅ **WebSocket** на порту 8080/ws - real-time обновления
- ✅ **База данных** - JSON файл с автосохранением
- ✅ **Домен**: `navorate.com`
- ✅ **Основная почта**: `main@navorate.com`

### Frontend (React + Vite)
- ✅ **API клиент** - подключение к backend
- ✅ **WebSocket клиент** - real-time обновления
- ✅ **Интерфейс** - просмотр писем и управление адресами
- ✅ **Уведомления** - о новых письмах

## 🚀 Запуск

### 1. Запуск Backend

```bash
cd mail-server
set CGO_ENABLED=0
go run cmd/server/main.go
```

### 2. Запуск Frontend (в другом терминале)

```bash
npm run dev
```

### 3. Открыть браузер

Перейти на `http://localhost:5173`

## 📧 Тестирование

### Отправка тестового письма

**Через PowerShell:**
```powershell
cd mail-server
.\test_send_mail.ps1
```

**Через Go:**
```bash
cd mail-server
go run test_smtp.go
```

## 🔧 API Endpoints

### Письма
- `GET /api/mails?page=1&limit=10&search=` - список писем
- `GET /api/mails/:id` - получить письмо
- `PUT /api/mails/:id/read` - отметить как прочитанное
- `DELETE /api/mails/:id` - удалить письмо
- `GET /api/stats` - статистика

### Виртуальные адреса
- `GET /api/virtual-addresses` - список адресов
- `POST /api/virtual-addresses` - создать адрес
  ```json
  {
    "address": "test@navorate.com",
    "mainMail": "main@navorate.com"
  }
  ```
- `POST /api/virtual-addresses/generate` - сгенерировать случайный
  ```json
  {
    "domain": "navorate.com",
    "mainMail": "main@navorate.com"
  }
  ```
- `PUT /api/virtual-addresses/:id` - обновить (активировать/деактивировать)
  ```json
  {
    "active": true
  }
  ```
- `DELETE /api/virtual-addresses/:id` - удалить адрес

### WebSocket
- `ws://localhost:8080/ws` - подключение

**Типы сообщений:**
```json
{
  "type": "new_mail",
  "data": { /* mail object */ }
}

{
  "type": "stats_update",
  "data": { /* stats object */ }
}
```

## 💡 Как использовать

### 1. Создание виртуального адреса

В интерфейсе:
- Нажмите "+" рядом с "Виртуальные адреса"
- Будет создан случайный адрес типа `quickfox1234@navorate.com`

Или через API:
```bash
curl -X POST http://localhost:8080/api/virtual-addresses/generate \
  -H "Content-Type: application/json" \
  -d '{"domain":"navorate.com","mainMail":"main@navorate.com"}'
```

### 2. Получение писем на виртуальный адрес

Отправьте письмо на созданный виртуальный адрес:
- Письмо автоматически переадресуется на `main@navorate.com`
- Появится в интерфейсе в реальном времени
- Будет показано от кого пришло и на какой виртуальный адрес

### 3. Просмотр письма

- Кликните на письмо в списке
- Оно автоматически отметится как прочитанное
- Увидите полное содержимое и всю информацию

## 🔐 Конфигурация

Создайте файл `.env` в папке `mail-server`:

```env
SMTP_DOMAIN=navorate.com
MAIN_MAIL=main@navorate.com
SERVER_PORT=8080
SMTP_PORT=25
```

## 📊 Структура данных

### Mail (Письмо)
```json
{
  "id": 1,
  "from": "sender@example.com",
  "to": "main@navorate.com",
  "forwardedFrom": "random1@navorate.com",
  "subject": "Test Subject",
  "body": "Full email body...",
  "preview": "Short preview...",
  "date": "2025-10-08T14:30:00Z",
  "read": false,
  "createdAt": "2025-10-08T14:30:00Z",
  "updatedAt": "2025-10-08T14:30:00Z"
}
```

### VirtualAddress (Виртуальный адрес)
```json
{
  "id": 1,
  "address": "random1@navorate.com",
  "mainMail": "main@navorate.com",
  "active": true,
  "mailCount": 5,
  "createdAt": "2025-10-08T14:30:00Z",
  "updatedAt": "2025-10-08T14:30:00Z"
}
```

## 🎯 Следующие шаги

1. **Настройка DNS** - добавить MX записи для домена
2. **SSL/TLS** - настроить HTTPS для API
3. **Аутентификация** - добавить реальную авторизацию
4. **Фильтры** - спам-фильтры и правила
5. **Экспорт** - возможность экспорта писем

## 📝 Примечания

- SMTP сервер работает на порту 25 (может потребоваться права администратора)
- WebSocket автоматически переподключается при обрыве связи
- База данных сохраняется в файл `mail.db` автоматически при каждом изменении
- Виртуальные адреса генерируются в формате `adjective+noun+number@domain`

## 🐛 Возможные проблемы

### Порт 25 занят
```bash
# Проверить, что использует порт 25
netstat -ano | findstr :25

# Изменить порт в конфигурации
set SMTP_PORT=2525
```

### CORS ошибки
Убедитесь, что backend запущен и CORS настроен правильно.

### WebSocket не подключается
Проверьте, что backend запущен и доступен на `localhost:8080`.

