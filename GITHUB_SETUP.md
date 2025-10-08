# Загрузка проекта на GitHub

## 🚀 Пошаговая инструкция

### 1. Создание репозитория на GitHub

1. Зайдите на [GitHub.com](https://github.com)
2. Нажмите **"New repository"**
3. Заполните:
   - **Repository name**: `navorate-mail-server`
   - **Description**: `Universal mail server with virtual addresses management`
   - **Visibility**: `Public` (или `Private` если хотите)
   - **НЕ** добавляйте README, .gitignore, лицензию (у нас уже есть)

### 2. Инициализация Git в проекте

```bash
# В папке проекта
git init
git add .
git commit -m "Initial commit: Navorate Mail Server"
```

### 3. Подключение к GitHub

```bash
# Замените YOUR_USERNAME на ваш GitHub username
git remote add origin https://github.com/YOUR_USERNAME/navorate-mail-server.git
git branch -M main
git push -u origin main
```

### 4. Проверка

Зайдите на ваш репозиторий на GitHub - все файлы должны быть загружены.

## 📁 Структура репозитория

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
├── .gitignore            # Игнорируемые файлы
├── README.md             # Описание проекта
├── DEPLOY.md             # Инструкция по деплою
├── deploy.sh             # Скрипт автоматического деплоя
├── Dockerfile            # Docker образ
├── docker-compose.yml    # Docker Compose
└── nginx.conf            # Конфигурация Nginx
```

## 🔐 Безопасность

### Что НЕ попадет в репозиторий (благодаря .gitignore):

- `node_modules/` - зависимости Node.js
- `dist/` - собранный фронтенд
- `*.db` - файлы базы данных
- `.env` - переменные окружения
- Логи и временные файлы

### Что попадет:

- ✅ Исходный код
- ✅ Конфигурационные файлы
- ✅ Документация
- ✅ Скрипты деплоя

## 🚀 Деплой на сервер

После загрузки на GitHub, на сервере выполните:

```bash
# Клонирование
git clone https://github.com/YOUR_USERNAME/navorate-mail-server.git
cd navorate-mail-server

# Автоматический деплой
chmod +x deploy.sh
./deploy.sh
```

## 📝 Обновления

Для обновления на сервере:

```bash
cd navorate-mail-server
git pull origin main
./deploy.sh
```

## 🐳 Docker деплой

Альтернативно, можно использовать Docker:

```bash
# Клонирование
git clone https://github.com/YOUR_USERNAME/navorate-mail-server.git
cd navorate-mail-server

# Запуск через Docker Compose
docker-compose up -d
```

## 🔧 Настройка домена

После деплоя настройте DNS записи:

```
navorate.com.    IN    A    YOUR_SERVER_IP
www.navorate.com.    IN    A    YOUR_SERVER_IP
navorate.com.    IN    MX    10    mail.navorate.com.
mail.navorate.com.    IN    A    YOUR_SERVER_IP
```

## 📞 Поддержка

Если возникли проблемы:

1. Проверьте логи: `sudo journalctl -u navorate-mail -f`
2. Проверьте статус: `sudo systemctl status navorate-mail`
3. Проверьте порты: `sudo netstat -tlnp | grep :8080`
4. Создайте issue в репозитории
