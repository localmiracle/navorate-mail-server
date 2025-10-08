package handlers

import (
	"math/rand"
	"mail-server/internal/models"
	"mail-server/pkg/database"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type VirtualAddressHandler struct {
	db database.DatabaseInterface
}

func NewVirtualAddressHandler(db database.DatabaseInterface) *VirtualAddressHandler {
	return &VirtualAddressHandler{db: db}
}

// GetVirtualAddresses возвращает список виртуальных адресов
func (h *VirtualAddressHandler) GetVirtualAddresses(c *gin.Context) {
	addresses, err := h.db.GetVirtualAddresses()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get virtual addresses"})
		return
	}
	c.JSON(http.StatusOK, addresses)
}

// CreateVirtualAddress создает новый виртуальный адрес
func (h *VirtualAddressHandler) CreateVirtualAddress(c *gin.Context) {
	var req struct {
		Address  string `json:"address" binding:"required"`
		MainMail string `json:"mainMail" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Проверяем, что адрес содержит домен
	if !strings.Contains(req.Address, "@") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid email address"})
		return
	}

	address := models.VirtualAddress{
		Address:  req.Address,
		MainMail: req.MainMail,
		Active:   true,
	}

	if err := h.db.CreateVirtualAddress(&address); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create virtual address"})
		return
	}

	c.JSON(http.StatusCreated, address)
}

// UpdateVirtualAddress обновляет виртуальный адрес
func (h *VirtualAddressHandler) UpdateVirtualAddress(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid address ID"})
		return
	}

	var req struct {
		Active *bool `json:"active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Получаем все адреса и находим нужный
	addresses, err := h.db.GetVirtualAddresses()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get virtual addresses"})
		return
	}

	var address *models.VirtualAddress
	for _, addr := range addresses {
		if addr.ID == uint(id) {
			address = &addr
			break
		}
	}

	if address == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Virtual address not found"})
		return
	}

	// Обновляем только активность
	if req.Active != nil {
		address.Active = *req.Active
	}

	if err := h.db.UpdateVirtualAddress(address); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update virtual address"})
		return
	}

	c.JSON(http.StatusOK, address)
}

// DeleteVirtualAddress удаляет виртуальный адрес
func (h *VirtualAddressHandler) DeleteVirtualAddress(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid address ID"})
		return
	}

	if err := h.db.DeleteVirtualAddress(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete virtual address"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Virtual address deleted"})
}

// GenerateVirtualAddress генерирует случайный виртуальный адрес
func (h *VirtualAddressHandler) GenerateVirtualAddress(c *gin.Context) {
	var req struct {
		Domain   string `json:"domain" binding:"required"`
		MainMail string `json:"mainMail" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Генерируем случайный адрес
	randomName := generateRandomName()
	address := randomName + "@" + req.Domain

	// Проверяем, что адрес не существует
	addresses, err := h.db.GetVirtualAddresses()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check existing addresses"})
		return
	}

	for _, addr := range addresses {
		if addr.Address == address {
			// Если существует, генерируем новый
			randomName = generateRandomName()
			address = randomName + "@" + req.Domain
			break
		}
	}

	virtualAddress := models.VirtualAddress{
		Address:  address,
		MainMail: req.MainMail,
		Active:   true,
	}

	if err := h.db.CreateVirtualAddress(&virtualAddress); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create virtual address"})
		return
	}

	c.JSON(http.StatusCreated, virtualAddress)
}

// generateRandomName генерирует случайное имя для виртуального адреса
func generateRandomName() string {
	// Простая генерация случайного имени
	// В реальном проекте можно использовать более сложную логику
	rand.Seed(time.Now().UnixNano())
	adjectives := []string{"quick", "smart", "bright", "cool", "fast", "strong", "wise", "bold"}
	nouns := []string{"fox", "bear", "wolf", "eagle", "lion", "tiger", "shark", "hawk"}
	numbers := rand.Intn(9999) + 1
	
	adj := adjectives[rand.Intn(len(adjectives))]
	noun := nouns[rand.Intn(len(nouns))]
	
	return adj + noun + strconv.Itoa(numbers)
}
