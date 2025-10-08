package database

import "mail-server/internal/models"

type DatabaseInterface interface {
	// Mail operations
	CreateMail(mail *models.Mail) error
	GetMails(offset, limit int, search string) ([]models.Mail, int64, error)
	GetMail(id uint) (*models.Mail, error)
	UpdateMail(mail *models.Mail) error
	DeleteMail(id uint) error

	// Virtual Address operations
	CreateVirtualAddress(addr *models.VirtualAddress) error
	GetVirtualAddresses() ([]models.VirtualAddress, error)
	UpdateVirtualAddress(addr *models.VirtualAddress) error
	DeleteVirtualAddress(id uint) error
	UpdateVirtualAddressCount(address string) error

	// Stats
	GetStats() (totalMails, unreadMails, virtualAddresses int64, err error)

	// Close
	Close() error
}
