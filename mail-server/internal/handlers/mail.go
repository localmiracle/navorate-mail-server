package handlers

import (
	"mail-server/pkg/database"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MailHandler struct {
	db database.DatabaseInterface
}

func NewMailHandler(db database.DatabaseInterface) *MailHandler {
	return &MailHandler{db: db}
}

// GetMails возвращает список писем с пагинацией
func (h *MailHandler) GetMails(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")

	offset := (page - 1) * limit

	mails, total, err := h.db.GetMails(offset, limit, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get mails"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"mails": mails,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

// GetMail возвращает конкретное письмо
func (h *MailHandler) GetMail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mail ID"})
		return
	}

	mail, err := h.db.GetMail(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get mail"})
		return
	}
	if mail == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mail not found"})
		return
	}

	// Отмечаем как прочитанное
	mail.Read = true
	h.db.UpdateMail(mail)

	c.JSON(http.StatusOK, mail)
}

// MarkAsRead отмечает письмо как прочитанное
func (h *MailHandler) MarkAsRead(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mail ID"})
		return
	}

	mail, err := h.db.GetMail(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get mail"})
		return
	}
	if mail == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mail not found"})
		return
	}

	mail.Read = true
	if err := h.db.UpdateMail(mail); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update mail"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Mail marked as read"})
}

// DeleteMail удаляет письмо
func (h *MailHandler) DeleteMail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mail ID"})
		return
	}

	if err := h.db.DeleteMail(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete mail"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Mail deleted"})
}

// GetStats возвращает статистику
func (h *MailHandler) GetStats(c *gin.Context) {
	totalMails, unreadMails, virtualAddresses, err := h.db.GetStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"totalMails":        totalMails,
		"unreadMails":       unreadMails,
		"virtualAddresses":  virtualAddresses,
	})
}
