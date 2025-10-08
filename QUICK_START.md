# 🚀 Быстрый старт Navorate Mail Server

## 📋 Что у вас есть

✅ **Полнофункциональный почтовый сервер** на Go  
✅ **Веб-интерфейс** на React  
✅ **SMTP сервер** для приема писем  
✅ **REST API** для управления  
✅ **WebSocket** для real-time обновлений  
✅ **Виртуальные адреса** - неограниченное количество email адресов  
✅ **Автоматическая переадресация** всех писем в один интерфейс  

## 🎯 Как это работает

1. **Основная почта**: `main@navorate.com`
2. **Виртуальные адреса**: `random1@navorate.com`, `random2@navorate.com`, etc.
3. **Переадресация**: Все письма на виртуальные адреса → `main@navorate.com`
4. **Интерфейс**: Просмотр всех писем в одном месте с указанием источника

## 🚀 Загрузка на GitHub

### 1. Создайте репозиторий на GitHub
- Название: `navorate-mail-server`
- Публичный или приватный

### 2. Загрузите код
```bash
git init
git add .
git commit -m "Initial commit: Navorate Mail Server"
git remote add origin https://github.com/YOUR_USERNAME/navorate-mail-server.git
git push -u origin main
```

## 🖥️ Деплой на сервер

### Вариант 1: Автоматический деплой
```bash
git clone https://github.com/YOUR_USERNAME/navorate-mail-server.git
cd navorate-mail-server
chmod +x deploy.sh
./deploy.sh
```

### Вариант 2: Docker
```bash
git clone https://github.com/YOUR_USERNAME/navorate-mail-server.git
cd navorate-mail-server
docker-compose up -d
```

## 🌐 Настройка домена

### DNS записи:
```
navorate.com.    IN    A    YOUR_SERVER_IP
navorate.com.    IN    MX    10    mail.navorate.com.
mail.navorate.com.    IN    A    YOUR_SERVER_IP
```

### SSL сертификат:
```bash
sudo certbot --nginx -d navorate.com -d www.navorate.com
```

## 📧 Тестирование

### 1. Создайте виртуальный адрес
- Откройте `https://navorate.com`
- Войдите в систему
- Нажмите "+" для создания виртуального адреса

### 2. Отправьте тестовое письмо
```bash
# На сервере
cd navorate-mail-server
./test_send_mail.ps1
```

### 3. Проверьте в интерфейсе
- Письмо должно появиться автоматически
- Показывается от кого и на какой виртуальный адрес

## 🔧 Конфигурация

### Переменные окружения:
```env
SMTP_DOMAIN=navorate.com
MAIN_MAIL=main@navorate.com
SERVER_PORT=8080
SMTP_PORT=25
```

### API Endpoints:
- `GET /api/mails` - список писем
- `GET /api/virtual-addresses` - виртуальные адреса
- `POST /api/virtual-addresses/generate` - создать адрес
- `ws://navorate.com/ws` - WebSocket

## 📊 Мониторинг

### Логи:
```bash
sudo journalctl -u navorate-mail -f
```

### Статус:
```bash
sudo systemctl status navorate-mail
```

### API проверка:
```bash
curl https://navorate.com/api/health
```

## 🛡️ Безопасность

✅ **HTTPS** с Let's Encrypt  
✅ **Rate limiting** в Nginx  
✅ **Security headers**  
✅ **Firewall** настройки  
✅ **Fail2ban** защита  

## 📝 Обновления

```bash
cd navorate-mail-server
git pull origin main
./deploy.sh
```

## 🎉 Готово!

Ваш почтовый сервер готов к работе:

- **Веб-интерфейс**: `https://navorate.com`
- **API**: `https://navorate.com/api/`
- **SMTP**: `mail.navorate.com:25`
- **Основная почта**: `main@navorate.com`

Создавайте виртуальные адреса и используйте их для регистрации на сайтах - все письма будут приходить в один интерфейс! 🚀
