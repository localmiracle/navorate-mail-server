# Деплой на сервер

## 🚀 Подготовка сервера

### 1. Установка зависимостей

**Ubuntu/Debian:**
```bash
# Обновление системы
sudo apt update && sudo apt upgrade -y

# Установка Go
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Установка Node.js
curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -
sudo apt-get install -y nodejs

# Установка nginx
sudo apt install nginx -y

# Установка PM2 для управления процессами
sudo npm install -g pm2
```

### 2. Настройка DNS

Добавьте MX записи для домена `navorate.com`:

```
navorate.com.    IN    MX    10    mail.navorate.com.
mail.navorate.com.    IN    A    YOUR_SERVER_IP
```

## 📦 Деплой приложения

### 1. Клонирование репозитория

```bash
git clone https://github.com/YOUR_USERNAME/navorate-mail-server.git
cd navorate-mail-server
```

### 2. Сборка фронтенда

```bash
npm install
npm run build
```

### 3. Сборка бекенда

```bash
cd mail-server
go mod tidy
go build -o mail-server cmd/server/main.go
```

### 4. Настройка переменных окружения

```bash
cd mail-server
cp config.env.example .env
nano .env
```

Содержимое `.env`:
```env
SMTP_DOMAIN=navorate.com
MAIN_MAIL=main@navorate.com
SERVER_PORT=8080
SMTP_PORT=25
DB_PATH=/opt/navorate-mail/mail.db
```

## 🔧 Настройка Nginx

Создайте конфигурацию:

```bash
sudo nano /etc/nginx/sites-available/navorate.com
```

Содержимое:
```nginx
server {
    listen 80;
    server_name navorate.com www.navorate.com;

    # Frontend
    location / {
        root /path/to/navorate-mail-server/dist;
        try_files $uri $uri/ /index.html;
    }

    # API
    location /api/ {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # WebSocket
    location /ws {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Активируйте конфигурацию:
```bash
sudo ln -s /etc/nginx/sites-available/navorate.com /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

## 🔐 SSL сертификат (Let's Encrypt)

```bash
sudo apt install certbot python3-certbot-nginx -y
sudo certbot --nginx -d navorate.com -d www.navorate.com
```

## 🚀 Запуск приложения

### 1. Создание systemd сервиса

```bash
sudo nano /etc/systemd/system/navorate-mail.service
```

Содержимое:
```ini
[Unit]
Description=Navorate Mail Server
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/path/to/navorate-mail-server/mail-server
ExecStart=/path/to/navorate-mail-server/mail-server/mail-server
Restart=always
RestartSec=5
Environment=SMTP_DOMAIN=navorate.com
Environment=MAIN_MAIL=main@navorate.com
Environment=SERVER_PORT=8080
Environment=SMTP_PORT=25

[Install]
WantedBy=multi-user.target
```

### 2. Запуск сервиса

```bash
sudo systemctl daemon-reload
sudo systemctl enable navorate-mail
sudo systemctl start navorate-mail
sudo systemctl status navorate-mail
```

## 🔥 Firewall

```bash
sudo ufw allow 22
sudo ufw allow 80
sudo ufw allow 443
sudo ufw allow 25
sudo ufw enable
```

## 📊 Мониторинг

### Логи

```bash
# Логи приложения
sudo journalctl -u navorate-mail -f

# Логи Nginx
sudo tail -f /var/log/nginx/access.log
sudo tail -f /var/log/nginx/error.log
```

### Проверка статуса

```bash
# Статус сервиса
sudo systemctl status navorate-mail

# Проверка портов
sudo netstat -tlnp | grep :8080
sudo netstat -tlnp | grep :25

# Проверка API
curl http://localhost:8080/health
```

## 🔄 Обновление

```bash
cd /path/to/navorate-mail-server
git pull origin main
npm run build
cd mail-server
go build -o mail-server cmd/server/main.go
sudo systemctl restart navorate-mail
```

## 🛡️ Безопасность

1. **Регулярные обновления:**
   ```bash
   sudo apt update && sudo apt upgrade -y
   ```

2. **Настройка fail2ban:**
   ```bash
   sudo apt install fail2ban -y
   sudo systemctl enable fail2ban
   ```

3. **Резервное копирование:**
   ```bash
   # Создание бэкапа базы данных
   cp /opt/navorate-mail/mail.db /backup/mail-$(date +%Y%m%d).db
   ```

## 📝 Примечания

- Убедитесь, что порт 25 не заблокирован провайдером
- Для продакшена рекомендуется использовать PostgreSQL вместо SQLite
- Настройте мониторинг и алерты
- Регулярно делайте бэкапы базы данных
