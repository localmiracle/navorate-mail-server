package database

import (
	"encoding/json"
	"log"
	"mail-server/internal/models"
	"os"
	"sync"
	"time"
)

type MemoryDatabase struct {
	mails            []models.Mail
	virtualAddresses []models.VirtualAddress
	domains          []models.Domain
	nextMailID       uint
	nextAddressID    uint
	nextDomainID     uint
	mutex            sync.RWMutex
	filePath         string
}

// Убеждаемся, что MemoryDatabase реализует DatabaseInterface
var _ DatabaseInterface = (*MemoryDatabase)(nil)

func NewMemory(databasePath string) (*MemoryDatabase, error) {
	db := &MemoryDatabase{
		mails:            make([]models.Mail, 0),
		virtualAddresses: make([]models.VirtualAddress, 0),
		domains:          make([]models.Domain, 0),
		nextMailID:       1,
		nextAddressID:    1,
		nextDomainID:     1,
		filePath:         databasePath,
	}

	// Загружаем данные из файла если существует
	if err := db.loadFromFile(); err != nil {
		log.Printf("Could not load from file: %v", err)
	}

	log.Println("Memory database initialized successfully")
	return db, nil
}

func (db *MemoryDatabase) loadFromFile() error {
	if _, err := os.Stat(db.filePath); os.IsNotExist(err) {
		return nil // Файл не существует, начинаем с пустой базы
	}

	data, err := os.ReadFile(db.filePath)
	if err != nil {
		return err
	}

	var backup struct {
		Mails            []models.Mail           `json:"mails"`
		VirtualAddresses []models.VirtualAddress `json:"virtual_addresses"`
		Domains          []models.Domain         `json:"domains"`
		NextMailID       uint                    `json:"next_mail_id"`
		NextAddressID    uint                    `json:"next_address_id"`
		NextDomainID     uint                    `json:"next_domain_id"`
	}

	if err := json.Unmarshal(data, &backup); err != nil {
		return err
	}

	db.mutex.Lock()
	defer db.mutex.Unlock()

	db.mails = backup.Mails
	db.virtualAddresses = backup.VirtualAddresses
	db.domains = backup.Domains
	db.nextMailID = backup.NextMailID
	db.nextAddressID = backup.NextAddressID
	db.nextDomainID = backup.NextDomainID

	return nil
}

func (db *MemoryDatabase) saveToFile() error {
	db.mutex.RLock()
	defer db.mutex.RUnlock()

	backup := struct {
		Mails            []models.Mail           `json:"mails"`
		VirtualAddresses []models.VirtualAddress `json:"virtual_addresses"`
		Domains          []models.Domain         `json:"domains"`
		NextMailID       uint                    `json:"next_mail_id"`
		NextAddressID    uint                    `json:"next_address_id"`
		NextDomainID     uint                    `json:"next_domain_id"`
	}{
		Mails:            db.mails,
		VirtualAddresses: db.virtualAddresses,
		Domains:          db.domains,
		NextMailID:       db.nextMailID,
		NextAddressID:    db.nextAddressID,
		NextDomainID:     db.nextDomainID,
	}

	data, err := json.MarshalIndent(backup, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(db.filePath, data, 0644)
}

// Mail operations
func (db *MemoryDatabase) CreateMail(mail *models.Mail) error {
	db.mutex.Lock()
	defer db.mutex.Unlock()

	mail.ID = db.nextMailID
	db.nextMailID++
	mail.CreatedAt = time.Now()
	mail.UpdatedAt = time.Now()

	db.mails = append(db.mails, *mail)
	return db.saveToFile()
}

func (db *MemoryDatabase) GetMails(offset, limit int, search string) ([]models.Mail, int64, error) {
	db.mutex.RLock()
	defer db.mutex.RUnlock()

	var filtered []models.Mail
	for _, mail := range db.mails {
		if search == "" ||
			contains(mail.Subject, search) ||
			contains(mail.From, search) ||
			contains(mail.ForwardedFrom, search) ||
			contains(mail.To, search) {
			filtered = append(filtered, mail)
		}
	}

	total := int64(len(filtered))

	// Пагинация
	start := offset
	end := offset + limit
	if start >= len(filtered) {
		return []models.Mail{}, total, nil
	}
	if end > len(filtered) {
		end = len(filtered)
	}

	return filtered[start:end], total, nil
}

func (db *MemoryDatabase) GetMail(id uint) (*models.Mail, error) {
	db.mutex.RLock()
	defer db.mutex.RUnlock()

	for _, mail := range db.mails {
		if mail.ID == id {
			return &mail, nil
		}
	}
	return nil, nil
}

func (db *MemoryDatabase) UpdateMail(mail *models.Mail) error {
	db.mutex.Lock()
	defer db.mutex.Unlock()

	for i, m := range db.mails {
		if m.ID == mail.ID {
			mail.UpdatedAt = time.Now()
			db.mails[i] = *mail
			return db.saveToFile()
		}
	}
	return nil
}

func (db *MemoryDatabase) DeleteMail(id uint) error {
	db.mutex.Lock()
	defer db.mutex.Unlock()

	for i, mail := range db.mails {
		if mail.ID == id {
			db.mails = append(db.mails[:i], db.mails[i+1:]...)
			return db.saveToFile()
		}
	}
	return nil
}

// Virtual Address operations
func (db *MemoryDatabase) CreateVirtualAddress(addr *models.VirtualAddress) error {
	db.mutex.Lock()
	defer db.mutex.Unlock()

	addr.ID = db.nextAddressID
	db.nextAddressID++
	addr.CreatedAt = time.Now()
	addr.UpdatedAt = time.Now()

	db.virtualAddresses = append(db.virtualAddresses, *addr)
	return db.saveToFile()
}

func (db *MemoryDatabase) GetVirtualAddresses() ([]models.VirtualAddress, error) {
	db.mutex.RLock()
	defer db.mutex.RUnlock()

	return db.virtualAddresses, nil
}

func (db *MemoryDatabase) UpdateVirtualAddress(addr *models.VirtualAddress) error {
	db.mutex.Lock()
	defer db.mutex.Unlock()

	for i, a := range db.virtualAddresses {
		if a.ID == addr.ID {
			addr.UpdatedAt = time.Now()
			db.virtualAddresses[i] = *addr
			return db.saveToFile()
		}
	}
	return nil
}

func (db *MemoryDatabase) DeleteVirtualAddress(id uint) error {
	db.mutex.Lock()
	defer db.mutex.Unlock()

	for i, addr := range db.virtualAddresses {
		if addr.ID == id {
			db.virtualAddresses = append(db.virtualAddresses[:i], db.virtualAddresses[i+1:]...)
			return db.saveToFile()
		}
	}
	return nil
}

func (db *MemoryDatabase) UpdateVirtualAddressCount(address string) error {
	db.mutex.Lock()
	defer db.mutex.Unlock()

	for i, addr := range db.virtualAddresses {
		if addr.Address == address {
			db.virtualAddresses[i].MailCount++
			db.virtualAddresses[i].UpdatedAt = time.Now()
			return db.saveToFile()
		}
	}
	return nil
}

// Stats
func (db *MemoryDatabase) GetStats() (totalMails, unreadMails, virtualAddresses int64, err error) {
	db.mutex.RLock()
	defer db.mutex.RUnlock()

	totalMails = int64(len(db.mails))
	virtualAddresses = int64(len(db.virtualAddresses))

	for _, mail := range db.mails {
		if !mail.Read {
			unreadMails++
		}
	}

	return totalMails, unreadMails, virtualAddresses, nil
}

func (db *MemoryDatabase) Close() error {
	return db.saveToFile()
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) &&
			(s[:len(substr)] == substr ||
				s[len(s)-len(substr):] == substr ||
				containsSubstring(s, substr))))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
