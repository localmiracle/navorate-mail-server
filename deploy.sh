#!/bin/bash

# Скрипт для автоматического деплоя Navorate Mail Server

set -e

echo "🚀 Начинаем деплой Navorate Mail Server..."

# Цвета для вывода
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Функция для вывода сообщений
log() {
    echo -e "${GREEN}[$(date +'%Y-%m-%d %H:%M:%S')] $1${NC}"
}

error() {
    echo -e "${RED}[ERROR] $1${NC}"
    exit 1
}

warning() {
    echo -e "${YELLOW}[WARNING] $1${NC}"
}

# Проверка зависимостей
check_dependencies() {
    log "Проверяем зависимости..."
    
    if ! command -v git &> /dev/null; then
        error "Git не установлен. Установите: sudo apt install git"
    fi
    
    if ! command -v go &> /dev/null; then
        error "Go не установлен. Установите Go 1.21+"
    fi
    
    if ! command -v node &> /dev/null; then
        error "Node.js не установлен. Установите Node.js 18+"
    fi
    
    if ! command -v npm &> /dev/null; then
        error "npm не установлен"
    fi
    
    log "Все зависимости установлены ✅"
}

# Сборка фронтенда
build_frontend() {
    log "Собираем фронтенд..."
    
    if [ ! -f "package.json" ]; then
        error "package.json не найден. Запустите скрипт из корня проекта"
    fi
    
    npm install
    npm run build
    
    if [ ! -d "dist" ]; then
        error "Сборка фронтенда не удалась"
    fi
    
    log "Фронтенд собран ✅"
}

# Сборка бекенда
build_backend() {
    log "Собираем бекенд..."
    
    cd mail-server
    
    if [ ! -f "go.mod" ]; then
        error "go.mod не найден в папке mail-server"
    fi
    
    go mod tidy
    go build -o mail-server cmd/server/main.go
    
    if [ ! -f "mail-server" ]; then
        error "Сборка бекенда не удалась"
    fi
    
    cd ..
    log "Бекенд собран ✅"
}

# Создание systemd сервиса
create_systemd_service() {
    log "Создаем systemd сервис..."
    
    PROJECT_PATH=$(pwd)
    
    sudo tee /etc/systemd/system/navorate-mail.service > /dev/null <<EOF
[Unit]
Description=Navorate Mail Server
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=$PROJECT_PATH/mail-server
ExecStart=$PROJECT_PATH/mail-server/mail-server
Restart=always
RestartSec=5
Environment=SMTP_DOMAIN=navorate.com
Environment=MAIN_MAIL=main@navorate.com
Environment=SERVER_PORT=8080
Environment=SMTP_PORT=25
Environment=DB_PATH=$PROJECT_PATH/mail-server/mail.db

[Install]
WantedBy=multi-user.target
EOF
    
    sudo systemctl daemon-reload
    sudo systemctl enable navorate-mail
    
    log "Systemd сервис создан ✅"
}

# Настройка Nginx
setup_nginx() {
    log "Настраиваем Nginx..."
    
    PROJECT_PATH=$(pwd)
    
    sudo tee /etc/nginx/sites-available/navorate.com > /dev/null <<EOF
server {
    listen 80;
    server_name navorate.com www.navorate.com;

    # Frontend
    location / {
        root $PROJECT_PATH/dist;
        try_files \$uri \$uri/ /index.html;
    }

    # API
    location /api/ {
        proxy_pass http://localhost:8080;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
    }

    # WebSocket
    location /ws {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
    }
}
EOF
    
    sudo ln -sf /etc/nginx/sites-available/navorate.com /etc/nginx/sites-enabled/
    sudo nginx -t
    sudo systemctl reload nginx
    
    log "Nginx настроен ✅"
}

# Запуск сервиса
start_service() {
    log "Запускаем сервис..."
    
    sudo systemctl start navorate-mail
    sleep 3
    
    if sudo systemctl is-active --quiet navorate-mail; then
        log "Сервис запущен ✅"
    else
        error "Не удалось запустить сервис"
    fi
}

# Проверка статуса
check_status() {
    log "Проверяем статус..."
    
    echo "Статус сервиса:"
    sudo systemctl status navorate-mail --no-pager
    
    echo -e "\nПроверка портов:"
    sudo netstat -tlnp | grep :8080 || warning "Порт 8080 не слушается"
    sudo netstat -tlnp | grep :25 || warning "Порт 25 не слушается"
    
    echo -e "\nПроверка API:"
    if curl -s http://localhost:8080/health > /dev/null; then
        log "API работает ✅"
    else
        warning "API не отвечает"
    fi
}

# Основная функция
main() {
    log "Начинаем деплой Navorate Mail Server"
    
    check_dependencies
    build_frontend
    build_backend
    create_systemd_service
    setup_nginx
    start_service
    check_status
    
    log "🎉 Деплой завершен успешно!"
    log "Откройте http://navorate.com в браузере"
    log "Для просмотра логов: sudo journalctl -u navorate-mail -f"
}

# Запуск
main "$@"
