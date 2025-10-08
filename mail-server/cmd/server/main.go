package main

import (
	"log"
	"mail-server/internal/config"
	"mail-server/internal/handlers"
	"mail-server/internal/websocket"
	"mail-server/pkg/database"
	"mail-server/pkg/smtp"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Загружаем конфигурацию
	cfg := config.Load()

	// Подключаемся к базе данных
	db, err := database.NewMemory(cfg.Database.Path)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Создаем WebSocket hub
	hub := websocket.NewHub()
	go hub.Run()

	// Создаем SMTP сервер
	smtpServer := smtp.New(
		cfg.SMTP.Host,
		cfg.SMTP.Port,
		cfg.SMTP.Domain,
		cfg.SMTP.MainMail,
		db,
	)

	// Запускаем SMTP сервер в отдельной горутине
	go func() {
		if err := smtpServer.Start(); err != nil {
			log.Fatal("SMTP server failed:", err)
		}
	}()

	// Настраиваем Gin
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// CORS middleware
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Создаем handlers
	mailHandler := handlers.NewMailHandler(db)
	virtualAddressHandler := handlers.NewVirtualAddressHandler(db)

	// API routes
	api := r.Group("/api")
	{
		// Mail routes
		api.GET("/mails", mailHandler.GetMails)
		api.GET("/mails/:id", mailHandler.GetMail)
		api.PUT("/mails/:id/read", mailHandler.MarkAsRead)
		api.DELETE("/mails/:id", mailHandler.DeleteMail)
		api.GET("/stats", mailHandler.GetStats)

		// Virtual address routes
		api.GET("/virtual-addresses", virtualAddressHandler.GetVirtualAddresses)
		api.POST("/virtual-addresses", virtualAddressHandler.CreateVirtualAddress)
		api.PUT("/virtual-addresses/:id", virtualAddressHandler.UpdateVirtualAddress)
		api.DELETE("/virtual-addresses/:id", virtualAddressHandler.DeleteVirtualAddress)
		api.POST("/virtual-addresses/generate", virtualAddressHandler.GenerateVirtualAddress)
	}

	// WebSocket route
	r.GET("/ws", hub.HandleWebSocket)

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Статические файлы (для фронтенда)
	r.Static("/static", "./web/dist")
	r.StaticFile("/", "./web/dist/index.html")

	log.Printf("Server starting on %s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("SMTP server running on %s:%d", cfg.SMTP.Host, cfg.SMTP.Port)
	log.Printf("WebSocket server running on %s:%s", cfg.WebSocket.Host, cfg.WebSocket.Port)

	if err := r.Run(cfg.Server.Host + ":" + cfg.Server.Port); err != nil {
		log.Fatal("Server failed:", err)
	}
}
